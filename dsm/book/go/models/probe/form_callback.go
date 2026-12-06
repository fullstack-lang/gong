// generated code - do not edit
package probe

import (
	"log"
	"slices"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/book/go/models"
)

// to avoid errors when time and slices packages are not used in the generated code
const _ = time.Nanosecond

var _ = slices.Delete([]string{"a"}, 0, 1)

var _ = log.Panicf

type FormCallbackIF = gongprobe.FormCallbackIF


type FormCallback[T models.PointerToGongstruct] struct {
	Instance     T
	CreationMode bool
	probe        *Probe
	formGroup    *form.FormGroup
	saveFields   func(instance T, probe *Probe, formGroup *form.FormGroup)
}

func NewFormCallback[T models.PointerToGongstruct](
	instance T,
	probe *Probe,
	formGroup *form.FormGroup,
	saveFields func(instance T, probe *Probe, formGroup *form.FormGroup),
) *FormCallback[T] {
	var zero T
	return &FormCallback[T]{
		Instance:     instance,
		CreationMode: instance == zero,
		probe:        probe,
		formGroup:    formGroup,
		saveFields:   saveFields,
	}
}

func (cb *FormCallback[T]) GetCreationMode() bool     { return cb.CreationMode }
func (cb *FormCallback[T]) GetInstance() any           { return cb.Instance }
func (cb *FormCallback[T]) GetGongstructName() string { return models.GetPointerToGongstructName[T]() }

func (cb *FormCallback[T]) OnSave() {
	cb.probe.stageOfInterest.Lock()
	defer cb.probe.stageOfInterest.Unlock()

	cb.probe.formStage.Checkout()

	var zero T
	if cb.Instance == zero {
		cb.Instance = cb.probe.stageOfInterest.GongNewInstance[T]()
	}

	cb.saveFields(cb.Instance, cb.probe, cb.formGroup)

	if cb.formGroup.HasSuppressButtonBeenPressed {
		cb.Instance.UnstageVoid(cb.probe.stageOfInterest)
	}

	cb.probe.stageOfInterest.Commit()
	updateProbeTable[T](cb.probe)

	if cb.CreationMode || cb.formGroup.HasSuppressButtonBeenPressed {
		cb.probe.formStage.Reset()
		newFormGroup := (&form.FormGroup{
			Name: FormName,
		}).Stage(cb.probe.formStage)
		newFormGroup.OnSave = NewFormCallback[T](
			*new(T),
			cb.probe,
			newFormGroup,
			cb.saveFields,
		)
		newInstance := models.GongNewInstance[T]()
		FillUpForm(newInstance, newFormGroup, cb.probe)
		cb.probe.formStage.Commit()
	}

	cb.probe.ux_tree()
}

// insertion point
func __gong__New__BookFormCallback(
	_instance *models.Book,
	probe *Probe,
	formGroup *form.FormGroup,
) (bookFormCallback *FormCallback[*models.Book]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveBookFields,
	)
}

type BookFormCallback = FormCallback[*models.Book]

func saveBookFields(
	_instance *models.Book,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Subtitle":
			FormDivBasicFieldToField(&(_instance.Subtitle), formDiv)
		case "Authors":
			FormDivBasicFieldToField(&(_instance.Authors), formDiv)
		case "VersionInfo":
			FormDivBasicFieldToField(&(_instance.VersionInfo), formDiv)
		case "Introduction":
			FormDivBasicFieldToField(&(_instance.Introduction), formDiv)
		case "LogoSVG":
			FormDivBasicFieldToField(&(_instance.LogoSVG), formDiv)
		case "Chapters":
			FormDivSliceOfPointersToField(_instance, "Chapters", &(_instance.Chapters), formDiv, probe)
		case "IsChaptersNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsChaptersNodeExpanded), formDiv)
		case "ChaptersWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ChaptersWhoseNodeIsExpanded", &(_instance.ChaptersWhoseNodeIsExpanded), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "LayoutDirection":
			FormDivEnumIntFieldToField(&(_instance.LayoutDirection), formDiv)
		case "DiagramBook:Books":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Books", func(owner *models.DiagramBook) *[]*models.Book { return &owner.Books })
		case "Library:Books":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Books", func(owner *models.Library) *[]*models.Book { return &owner.Books })
		case "Library:BooksWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "BooksWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Book { return &owner.BooksWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__BookShapeFormCallback(
	_instance *models.BookShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (bookshapeFormCallback *FormCallback[*models.BookShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveBookShapeFields,
	)
}

type BookShapeFormCallback = FormCallback[*models.BookShape]

func saveBookShapeFields(
	_instance *models.BookShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Book":
			FormDivSelectFieldToField(&(_instance.Book), probe.stageOfInterest, formDiv)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&(_instance.IsLayoutDirectionDifferent), formDiv)
		case "DiagramBook:Book_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Book_Shapes", func(owner *models.DiagramBook) *[]*models.BookShape { return &owner.Book_Shapes })
		}
	}
}

func __gong__New__ChapterFormCallback(
	_instance *models.Chapter,
	probe *Probe,
	formGroup *form.FormGroup,
) (chapterFormCallback *FormCallback[*models.Chapter]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveChapterFields,
	)
}

type ChapterFormCallback = FormCallback[*models.Chapter]

func saveChapterFields(
	_instance *models.Chapter,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "PrefixCode":
			FormDivBasicFieldToField(&(_instance.PrefixCode), formDiv)
		case "Summary":
			FormDivBasicFieldToField(&(_instance.Summary), formDiv)
		case "Paragraphs":
			FormDivSliceOfPointersToField(_instance, "Paragraphs", &(_instance.Paragraphs), formDiv, probe)
		case "Images":
			FormDivSliceOfPointersToField(_instance, "Images", &(_instance.Images), formDiv, probe)
		case "SubChapters":
			FormDivSliceOfPointersToField(_instance, "SubChapters", &(_instance.SubChapters), formDiv, probe)
		case "IsParagraphsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsParagraphsNodeExpanded), formDiv)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsImagesNodeExpanded), formDiv)
		case "IsSubChaptersNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSubChaptersNodeExpanded), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "LayoutDirection":
			FormDivEnumIntFieldToField(&(_instance.LayoutDirection), formDiv)
		case "Book:Chapters":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Chapters", func(owner *models.Book) *[]*models.Chapter { return &owner.Chapters })
		case "Book:ChaptersWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ChaptersWhoseNodeIsExpanded", func(owner *models.Book) *[]*models.Chapter { return &owner.ChaptersWhoseNodeIsExpanded })
		case "Chapter:SubChapters":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubChapters", func(owner *models.Chapter) *[]*models.Chapter { return &owner.SubChapters })
		case "DiagramBook:Chapters":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Chapters", func(owner *models.DiagramBook) *[]*models.Chapter { return &owner.Chapters })
		}
	}
}

func __gong__New__ChapterShapeFormCallback(
	_instance *models.ChapterShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (chaptershapeFormCallback *FormCallback[*models.ChapterShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveChapterShapeFields,
	)
}

type ChapterShapeFormCallback = FormCallback[*models.ChapterShape]

func saveChapterShapeFields(
	_instance *models.ChapterShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Chapter":
			FormDivSelectFieldToField(&(_instance.Chapter), probe.stageOfInterest, formDiv)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&(_instance.IsLayoutDirectionDifferent), formDiv)
		case "DiagramBook:Chapter_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Chapter_Shapes", func(owner *models.DiagramBook) *[]*models.ChapterShape { return &owner.Chapter_Shapes })
		}
	}
}

func __gong__New__DiagramBookFormCallback(
	_instance *models.DiagramBook,
	probe *Probe,
	formGroup *form.FormGroup,
) (diagrambookFormCallback *FormCallback[*models.DiagramBook]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveDiagramBookFields,
	)
}

type DiagramBookFormCallback = FormCallback[*models.DiagramBook]

func saveDiagramBookFields(
	_instance *models.DiagramBook,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&(_instance.IsChecked), formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&(_instance.IsEditable_), formDiv)
		case "IsShowPrefix":
			FormDivBasicFieldToField(&(_instance.IsShowPrefix), formDiv)
		case "IsShowPivotCorrespondences":
			FormDivBasicFieldToField(&(_instance.IsShowPivotCorrespondences), formDiv)
		case "IsInAutoLayoutMode":
			FormDivBasicFieldToField(&(_instance.IsInAutoLayoutMode), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&(_instance.DefaultBoxWidth), formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&(_instance.DefaultBoxHeigth), formDiv)
		case "Books":
			FormDivSliceOfPointersToField(_instance, "Books", &(_instance.Books), formDiv, probe)
		case "Book_Shapes":
			FormDivSliceOfPointersToField(_instance, "Book_Shapes", &(_instance.Book_Shapes), formDiv, probe)
		case "Chapters":
			FormDivSliceOfPointersToField(_instance, "Chapters", &(_instance.Chapters), formDiv, probe)
		case "Chapter_Shapes":
			FormDivSliceOfPointersToField(_instance, "Chapter_Shapes", &(_instance.Chapter_Shapes), formDiv, probe)
		case "Paragraphs":
			FormDivSliceOfPointersToField(_instance, "Paragraphs", &(_instance.Paragraphs), formDiv, probe)
		case "Paragraph_Shapes":
			FormDivSliceOfPointersToField(_instance, "Paragraph_Shapes", &(_instance.Paragraph_Shapes), formDiv, probe)
		case "Images":
			FormDivSliceOfPointersToField(_instance, "Images", &(_instance.Images), formDiv, probe)
		case "Image_Shapes":
			FormDivSliceOfPointersToField(_instance, "Image_Shapes", &(_instance.Image_Shapes), formDiv, probe)
		case "IsBooksNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsBooksNodeExpanded), formDiv)
		case "IsChaptersNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsChaptersNodeExpanded), formDiv)
		case "IsParagraphsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsParagraphsNodeExpanded), formDiv)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsImagesNodeExpanded), formDiv)
		case "Library:Diagrams":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Diagrams", func(owner *models.Library) *[]*models.DiagramBook { return &owner.Diagrams })
		case "Library:DiagramsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "DiagramsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.DiagramBook { return &owner.DiagramsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__ImageFormCallback(
	_instance *models.Image,
	probe *Probe,
	formGroup *form.FormGroup,
) (imageFormCallback *FormCallback[*models.Image]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveImageFields,
	)
}

type ImageFormCallback = FormCallback[*models.Image]

func saveImageFields(
	_instance *models.Image,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Caption":
			FormDivBasicFieldToField(&(_instance.Caption), formDiv)
		case "Format":
			FormDivEnumStringFieldToField(&(_instance.Format), formDiv)
		case "SvgContent":
			FormDivBasicFieldToField(&(_instance.SvgContent), formDiv)
		case "Base64Content":
			FormDivBasicFieldToField(&(_instance.Base64Content), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "Chapter:Images":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Images", func(owner *models.Chapter) *[]*models.Image { return &owner.Images })
		case "DiagramBook:Images":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Images", func(owner *models.DiagramBook) *[]*models.Image { return &owner.Images })
		case "Library:Images":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Images", func(owner *models.Library) *[]*models.Image { return &owner.Images })
		case "Library:ImagesWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ImagesWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Image { return &owner.ImagesWhoseNodeIsExpanded })
		case "Paragraph:Images":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Images", func(owner *models.Paragraph) *[]*models.Image { return &owner.Images })
		}
	}
}

func __gong__New__ImageShapeFormCallback(
	_instance *models.ImageShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (imageshapeFormCallback *FormCallback[*models.ImageShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveImageShapeFields,
	)
}

type ImageShapeFormCallback = FormCallback[*models.ImageShape]

func saveImageShapeFields(
	_instance *models.ImageShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Image":
			FormDivSelectFieldToField(&(_instance.Image), probe.stageOfInterest, formDiv)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&(_instance.IsLayoutDirectionDifferent), formDiv)
		case "DiagramBook:Image_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Image_Shapes", func(owner *models.DiagramBook) *[]*models.ImageShape { return &owner.Image_Shapes })
		}
	}
}

func __gong__New__LibraryFormCallback(
	_instance *models.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) (libraryFormCallback *FormCallback[*models.Library]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveLibraryFields,
	)
}

type LibraryFormCallback = FormCallback[*models.Library]

func saveLibraryFields(
	_instance *models.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SubLibraries":
			FormDivSliceOfPointersToField(_instance, "SubLibraries", &(_instance.SubLibraries), formDiv, probe)
		case "Books":
			FormDivSliceOfPointersToField(_instance, "Books", &(_instance.Books), formDiv, probe)
		case "Images":
			FormDivSliceOfPointersToField(_instance, "Images", &(_instance.Images), formDiv, probe)
		case "Diagrams":
			FormDivSliceOfPointersToField(_instance, "Diagrams", &(_instance.Diagrams), formDiv, probe)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&(_instance.IsRootLibrary), formDiv)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&(_instance.NbPixPerCharacter), formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&(_instance.LogoSVGFile), formDiv)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSubLibrariesNodeExpanded), formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "SubLibrariesWhoseNodeIsExpanded", &(_instance.SubLibrariesWhoseNodeIsExpanded), formDiv, probe)
		case "IsBooksNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsBooksNodeExpanded), formDiv)
		case "BooksWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "BooksWhoseNodeIsExpanded", &(_instance.BooksWhoseNodeIsExpanded), formDiv, probe)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsImagesNodeExpanded), formDiv)
		case "ImagesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ImagesWhoseNodeIsExpanded", &(_instance.ImagesWhoseNodeIsExpanded), formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsDiagramsNodeExpanded), formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "DiagramsWhoseNodeIsExpanded", &(_instance.DiagramsWhoseNodeIsExpanded), formDiv, probe)
		case "Library:SubLibraries":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubLibraries", func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries })
		case "Library:SubLibrariesWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubLibrariesWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Library { return &owner.SubLibrariesWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__ParagraphFormCallback(
	_instance *models.Paragraph,
	probe *Probe,
	formGroup *form.FormGroup,
) (paragraphFormCallback *FormCallback[*models.Paragraph]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveParagraphFields,
	)
}

type ParagraphFormCallback = FormCallback[*models.Paragraph]

func saveParagraphFields(
	_instance *models.Paragraph,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "IsShowNameInMarkdown":
			FormDivBasicFieldToField(&(_instance.IsShowNameInMarkdown), formDiv)
		case "Style":
			FormDivEnumStringFieldToField(&(_instance.Style), formDiv)
		case "MarkdownText":
			FormDivBasicFieldToField(&(_instance.MarkdownText), formDiv)
		case "Images":
			FormDivSliceOfPointersToField(_instance, "Images", &(_instance.Images), formDiv, probe)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsImagesNodeExpanded), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "LayoutDirection":
			FormDivEnumIntFieldToField(&(_instance.LayoutDirection), formDiv)
		case "Chapter:Paragraphs":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Paragraphs", func(owner *models.Chapter) *[]*models.Paragraph { return &owner.Paragraphs })
		case "DiagramBook:Paragraphs":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Paragraphs", func(owner *models.DiagramBook) *[]*models.Paragraph { return &owner.Paragraphs })
		}
	}
}

func __gong__New__ParagraphShapeFormCallback(
	_instance *models.ParagraphShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (paragraphshapeFormCallback *FormCallback[*models.ParagraphShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveParagraphShapeFields,
	)
}

type ParagraphShapeFormCallback = FormCallback[*models.ParagraphShape]

func saveParagraphShapeFields(
	_instance *models.ParagraphShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Paragraph":
			FormDivSelectFieldToField(&(_instance.Paragraph), probe.stageOfInterest, formDiv)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&(_instance.IsLayoutDirectionDifferent), formDiv)
		case "DiagramBook:Paragraph_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Paragraph_Shapes", func(owner *models.DiagramBook) *[]*models.ParagraphShape { return &owner.Paragraph_Shapes })
		}
	}
}


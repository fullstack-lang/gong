// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/book/go/models"
)

// ux_form updates the current form if there is one
func (probe *Probe) ux_form() {
	var formGroup *form.FormGroup
	for fg := range probe.formStage.FormGroups {
		formGroup = fg
	}
	if formGroup != nil {
		if onSave, ok := formGroup.OnSave.(FormCallbackIF); ok {
			if onSave.GetCreationMode() {
				FillUpFormFromGongstructName(probe, onSave.GetGongstructName(), true)
			} else {
				FillUpFormFromGongstruct(onSave.GetInstance(), probe)
			}
		}
	}
}

func FillUpFormFromGongstructName(
	probe *Probe,
	gongstructName string,
	isNewInstance bool,
) {
	formStage := probe.formStage
	formStage.Reset()

	var prefix string

	if isNewInstance {
		prefix = ""
	} else {
		prefix = ""
	}

	switch gongstructName {
	// insertion point
	case "Book":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Book Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__BookFormCallback(
			nil,
			probe,
			formGroup,
		)
		book := new(models.Book)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(book, formGroup, probe)
	case "BookShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "BookShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__BookShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		bookshape := new(models.BookShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(bookshape, formGroup, probe)
	case "Chapter":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Chapter Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ChapterFormCallback(
			nil,
			probe,
			formGroup,
		)
		chapter := new(models.Chapter)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(chapter, formGroup, probe)
	case "ChapterShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ChapterShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ChapterShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		chaptershape := new(models.ChapterShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(chaptershape, formGroup, probe)
	case "DiagramBook":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DiagramBook Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DiagramBookFormCallback(
			nil,
			probe,
			formGroup,
		)
		diagrambook := new(models.DiagramBook)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(diagrambook, formGroup, probe)
	case "Image":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Image Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ImageFormCallback(
			nil,
			probe,
			formGroup,
		)
		image := new(models.Image)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(image, formGroup, probe)
	case "ImageShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ImageShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ImageShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		imageshape := new(models.ImageShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(imageshape, formGroup, probe)
	case "Library":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Library Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LibraryFormCallback(
			nil,
			probe,
			formGroup,
		)
		library := new(models.Library)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(library, formGroup, probe)
	case "Paragraph":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Paragraph Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ParagraphFormCallback(
			nil,
			probe,
			formGroup,
		)
		paragraph := new(models.Paragraph)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(paragraph, formGroup, probe)
	case "ParagraphShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ParagraphShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ParagraphShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		paragraphshape := new(models.ParagraphShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(paragraphshape, formGroup, probe)
	}
	formStage.Commit()
}

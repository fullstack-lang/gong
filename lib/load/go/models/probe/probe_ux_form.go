// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/lib/load/go/models"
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
	case "DirectoryToSync":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DirectoryToSync Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DirectoryToSyncFormCallback(
			nil,
			probe,
			formGroup,
		)
		directorytosync := new(models.DirectoryToSync)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(directorytosync, formGroup, probe)
	case "DirectoryToUpload":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DirectoryToUpload Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DirectoryToUploadFormCallback(
			nil,
			probe,
			formGroup,
		)
		directorytoupload := new(models.DirectoryToUpload)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(directorytoupload, formGroup, probe)
	case "FileToDownload":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "FileToDownload Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__FileToDownloadFormCallback(
			nil,
			probe,
			formGroup,
		)
		filetodownload := new(models.FileToDownload)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(filetodownload, formGroup, probe)
	case "FileToUpload":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "FileToUpload Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__FileToUploadFormCallback(
			nil,
			probe,
			formGroup,
		)
		filetoupload := new(models.FileToUpload)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(filetoupload, formGroup, probe)
	case "Message":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Message Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__MessageFormCallback(
			nil,
			probe,
			formGroup,
		)
		message := new(models.Message)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(message, formGroup, probe)
	}
	formStage.Commit()
}

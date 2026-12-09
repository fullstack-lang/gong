// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/app/git/go/models"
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
	case "CommitEntry":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "CommitEntry Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__CommitEntryFormCallback(
			nil,
			probe,
			formGroup,
		)
		commitentry := new(models.CommitEntry)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(commitentry, formGroup, probe)
	case "FileStatus":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "FileStatus Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__FileStatusFormCallback(
			nil,
			probe,
			formGroup,
		)
		filestatus := new(models.FileStatus)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(filestatus, formGroup, probe)
	case "Repository":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Repository Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RepositoryFormCallback(
			nil,
			probe,
			formGroup,
		)
		repository := new(models.Repository)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(repository, formGroup, probe)
	}
	formStage.Commit()
}

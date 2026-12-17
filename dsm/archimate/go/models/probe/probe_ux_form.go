// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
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
	case "ArchimateElement":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ArchimateElement Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ArchimateElementFormCallback(
			nil,
			probe,
			formGroup,
		)
		archimateelement := new(models.ArchimateElement)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(archimateelement, formGroup, probe)
	case "ConnectionShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ConnectionShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ConnectionShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		connectionshape := new(models.ConnectionShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(connectionshape, formGroup, probe)
	case "ControlPointShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ControlPointShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ControlPointShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		controlpointshape := new(models.ControlPointShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(controlpointshape, formGroup, probe)
	case "Diagram":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Diagram Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DiagramFormCallback(
			nil,
			probe,
			formGroup,
		)
		diagram := new(models.Diagram)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(diagram, formGroup, probe)
	case "DiagramGroupShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DiagramGroupShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DiagramGroupShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		diagramgroupshape := new(models.DiagramGroupShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(diagramgroupshape, formGroup, probe)
	case "DiagramNoteShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DiagramNoteShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DiagramNoteShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		diagramnoteshape := new(models.DiagramNoteShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(diagramnoteshape, formGroup, probe)
	case "ElementShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ElementShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ElementShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		elementshape := new(models.ElementShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(elementshape, formGroup, probe)
	case "Folder":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Folder Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__FolderFormCallback(
			nil,
			probe,
			formGroup,
		)
		folder := new(models.Folder)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(folder, formGroup, probe)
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
	case "Property":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Property Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__PropertyFormCallback(
			nil,
			probe,
			formGroup,
		)
		property := new(models.Property)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(property, formGroup, probe)
	case "Relationship":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Relationship Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__RelationshipFormCallback(
			nil,
			probe,
			formGroup,
		)
		relationship := new(models.Relationship)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(relationship, formGroup, probe)
	}
	formStage.Commit()
}

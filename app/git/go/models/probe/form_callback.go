// generated code - do not edit
package probe

import (
	"log"
	"slices"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/app/git/go/models"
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
func __gong__New__CommitEntryFormCallback(
	_instance *models.CommitEntry,
	probe *Probe,
	formGroup *form.FormGroup,
) (commitentryFormCallback *FormCallback[*models.CommitEntry]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveCommitEntryFields,
	)
}

type CommitEntryFormCallback = FormCallback[*models.CommitEntry]

func saveCommitEntryFields(
	_instance *models.CommitEntry,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Hash":
			FormDivBasicFieldToField(&(_instance.Hash), formDiv)
		case "ShortHash":
			FormDivBasicFieldToField(&(_instance.ShortHash), formDiv)
		case "Subject":
			FormDivBasicFieldToField(&(_instance.Subject), formDiv)
		case "AuthorName":
			FormDivBasicFieldToField(&(_instance.AuthorName), formDiv)
		case "AuthorEmail":
			FormDivBasicFieldToField(&(_instance.AuthorEmail), formDiv)
		case "CommittedAt":
			FormDivTimeFieldToField(&(_instance.CommittedAt), formDiv, false)
		case "FilesChanged":
			FormDivBasicFieldToField(&(_instance.FilesChanged), formDiv)
		case "Additions":
			FormDivBasicFieldToField(&(_instance.Additions), formDiv)
		case "Deletions":
			FormDivBasicFieldToField(&(_instance.Deletions), formDiv)
		case "Message":
			FormDivBasicFieldToField(&(_instance.Message), formDiv)
		case "UnifiedPatch":
			FormDivBasicFieldToField(&(_instance.UnifiedPatch), formDiv)
		case "Repository:Commits":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Commits", func(owner *models.Repository) *[]*models.CommitEntry { return &owner.Commits })
		}
	}
}

func __gong__New__FileStatusFormCallback(
	_instance *models.FileStatus,
	probe *Probe,
	formGroup *form.FormGroup,
) (filestatusFormCallback *FormCallback[*models.FileStatus]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveFileStatusFields,
	)
}

type FileStatusFormCallback = FormCallback[*models.FileStatus]

func saveFileStatusFields(
	_instance *models.FileStatus,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "FilePath":
			FormDivBasicFieldToField(&(_instance.FilePath), formDiv)
		case "Area":
			FormDivEnumStringFieldToField(&(_instance.Area), formDiv)
		case "StatusCode":
			FormDivBasicFieldToField(&(_instance.StatusCode), formDiv)
		case "IsStaged":
			FormDivBasicFieldToField(&(_instance.IsStaged), formDiv)
		case "IsBinary":
			FormDivBasicFieldToField(&(_instance.IsBinary), formDiv)
		case "Additions":
			FormDivBasicFieldToField(&(_instance.Additions), formDiv)
		case "Deletions":
			FormDivBasicFieldToField(&(_instance.Deletions), formDiv)
		case "UnifiedDiff":
			FormDivBasicFieldToField(&(_instance.UnifiedDiff), formDiv)
		case "Repository:StagedFiles":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "StagedFiles", func(owner *models.Repository) *[]*models.FileStatus { return &owner.StagedFiles })
		case "Repository:UnstagedFiles":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "UnstagedFiles", func(owner *models.Repository) *[]*models.FileStatus { return &owner.UnstagedFiles })
		}
	}
}

func __gong__New__RepositoryFormCallback(
	_instance *models.Repository,
	probe *Probe,
	formGroup *form.FormGroup,
) (repositoryFormCallback *FormCallback[*models.Repository]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveRepositoryFields,
	)
}

type RepositoryFormCallback = FormCallback[*models.Repository]

func saveRepositoryFields(
	_instance *models.Repository,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "RepoState":
			FormDivEnumStringFieldToField(&(_instance.RepoState), formDiv)
		case "BranchName":
			FormDivBasicFieldToField(&(_instance.BranchName), formDiv)
		case "HeadShortHash":
			FormDivBasicFieldToField(&(_instance.HeadShortHash), formDiv)
		case "TotalFilesCount":
			FormDivBasicFieldToField(&(_instance.TotalFilesCount), formDiv)
		case "AuthorName":
			FormDivBasicFieldToField(&(_instance.AuthorName), formDiv)
		case "AuthorEmail":
			FormDivBasicFieldToField(&(_instance.AuthorEmail), formDiv)
		case "CommitMessage":
			FormDivBasicFieldToField(&(_instance.CommitMessage), formDiv)
		case "AutoStageAll":
			FormDivBasicFieldToField(&(_instance.AutoStageAll), formDiv)
		case "StatusBanner":
			FormDivBasicFieldToField(&(_instance.StatusBanner), formDiv)
		case "SelectionKind":
			FormDivEnumStringFieldToField(&(_instance.SelectionKind), formDiv)
		case "SelectedKey":
			FormDivBasicFieldToField(&(_instance.SelectedKey), formDiv)
		case "IsStagedNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsStagedNodeExpanded), formDiv)
		case "IsUnstagedNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsUnstagedNodeExpanded), formDiv)
		case "IsCommitsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsCommitsNodeExpanded), formDiv)
		case "StagedFiles":
			FormDivSliceOfPointersToField(_instance, "StagedFiles", &(_instance.StagedFiles), formDiv, probe)
		case "UnstagedFiles":
			FormDivSliceOfPointersToField(_instance, "UnstagedFiles", &(_instance.UnstagedFiles), formDiv, probe)
		case "Commits":
			FormDivSliceOfPointersToField(_instance, "Commits", &(_instance.Commits), formDiv, probe)
		}
	}
}


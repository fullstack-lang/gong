// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/app/git/go/models"
)

const FormName = "Form"

var _ = strings.Join

func FillUpForm(
	instance any,
	formGroup *form.FormGroup,
	probe *Probe,
) {

	switch instanceWithInferedType := any(instance).(type) {
	// insertion point
	case *models.CommitEntry:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Hash", instanceWithInferedType.Hash, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ShortHash", instanceWithInferedType.ShortHash, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Subject", instanceWithInferedType.Subject, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AuthorName", instanceWithInferedType.AuthorName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AuthorEmail", instanceWithInferedType.AuthorEmail, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CommittedAt", instanceWithInferedType.CommittedAt, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FilesChanged", instanceWithInferedType.FilesChanged, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Additions", instanceWithInferedType.Additions, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Deletions", instanceWithInferedType.Deletions, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Message", instanceWithInferedType.Message, instanceWithInferedType, probe.formStage, formGroup,
			true, true, 600, true, 200, false)
		BasicFieldtoForm("UnifiedPatch", instanceWithInferedType.UnifiedPatch, instanceWithInferedType, probe.formStage, formGroup,
			true, true, 600, true, 400, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Repository",
			"Commits",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Repository) []*models.CommitEntry {
				return owner.Commits
			})

	case *models.FileStatus:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FilePath", instanceWithInferedType.FilePath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("Area", instanceWithInferedType.Area, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("StatusCode", instanceWithInferedType.StatusCode, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsStaged", instanceWithInferedType.IsStaged, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsBinary", instanceWithInferedType.IsBinary, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Additions", instanceWithInferedType.Additions, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Deletions", instanceWithInferedType.Deletions, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("UnifiedDiff", instanceWithInferedType.UnifiedDiff, instanceWithInferedType, probe.formStage, formGroup,
			true, true, 600, true, 400, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Repository",
			"StagedFiles",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Repository) []*models.FileStatus {
				return owner.StagedFiles
			})
		AssociationReverseSliceToForm(
			"Repository",
			"UnstagedFiles",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Repository) []*models.FileStatus {
				return owner.UnstagedFiles
			})

	case *models.Repository:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("RepoState", instanceWithInferedType.RepoState, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("BranchName", instanceWithInferedType.BranchName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("HeadShortHash", instanceWithInferedType.HeadShortHash, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TotalFilesCount", instanceWithInferedType.TotalFilesCount, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AuthorName", instanceWithInferedType.AuthorName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AuthorEmail", instanceWithInferedType.AuthorEmail, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CommitMessage", instanceWithInferedType.CommitMessage, instanceWithInferedType, probe.formStage, formGroup,
			true, true, 500, true, 150, false)
		BasicFieldtoForm("AutoStageAll", instanceWithInferedType.AutoStageAll, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StatusBanner", instanceWithInferedType.StatusBanner, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("SelectionKind", instanceWithInferedType.SelectionKind, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("SelectedKey", instanceWithInferedType.SelectedKey, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsStagedNodeExpanded", instanceWithInferedType.IsStagedNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsUnstagedNodeExpanded", instanceWithInferedType.IsUnstagedNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsCommitsNodeExpanded", instanceWithInferedType.IsCommitsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("StagedFiles", instanceWithInferedType, &instanceWithInferedType.StagedFiles, formGroup, probe)
		AssociationSliceToForm("UnstagedFiles", instanceWithInferedType, &instanceWithInferedType.UnstagedFiles, formGroup, probe)
		AssociationSliceToForm("Commits", instanceWithInferedType, &instanceWithInferedType.Commits, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	default:
		_ = instanceWithInferedType
	}
}

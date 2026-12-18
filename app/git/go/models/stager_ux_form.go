package models

import (
	"fmt"
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
)

type nativeOpenPathSaveCallback struct {
	stager    *Stager
	formStage *form.Stage
	pathField *form.FormFieldString
}

func (cb *nativeOpenPathSaveCallback) OnSave() {
	if cb.formStage == nil || cb.pathField == nil {
		return
	}
	cb.formStage.Checkout()
	cb.stager.handleOpenNativePath(cb.pathField.Value)
}

type initRepoFormSaveCallback struct {
	stager      *Stager
	formStage   *form.Stage
	branchField *form.FormFieldString
	pathField   *form.FormFieldString
}

func (cb *initRepoFormSaveCallback) OnSave() {
	if cb.formStage == nil {
		return
	}
	cb.formStage.Checkout()
	if cb.pathField != nil && strings.TrimSpace(cb.pathField.Value) != "" && strings.TrimSpace(cb.pathField.Value) != cb.stager.nativeDirInput {
		cb.stager.handleOpenNativePath(cb.pathField.Value)
		return
	}
	branch := "main"
	if cb.branchField != nil && strings.TrimSpace(cb.branchField.Value) != "" {
		branch = strings.TrimSpace(cb.branchField.Value)
	}
	cb.stager.mu.Lock()
	cb.stager.defaultBranch = branch
	cb.stager.mu.Unlock()
	cb.stager.handleInitRepo(branch)
}

type prepareGitFolderFormSaveCallback struct {
	stager      *Stager
	formStage   *form.Stage
	branchField *form.FormFieldString
}

func (cb *prepareGitFolderFormSaveCallback) OnSave() {
	if cb.formStage == nil {
		return
	}
	cb.formStage.Checkout()
	branch := "main"
	if cb.branchField != nil && strings.TrimSpace(cb.branchField.Value) != "" {
		branch = strings.TrimSpace(cb.branchField.Value)
	}
	cb.stager.mu.Lock()
	cb.stager.defaultBranch = branch
	cb.stager.mu.Unlock()
	cb.stager.handlePrepareGitFolder(branch)
}

type commitFormSaveCallback struct {
	stager          *Stager
	formStage       *form.Stage
	authorNameField *form.FormFieldString
	authorMailField *form.FormFieldString
	messageField    *form.FormFieldString
	autoStageBox    *form.CheckBox
	pathField       *form.FormFieldString
}

func (cb *commitFormSaveCallback) OnSave() {
	if cb.formStage == nil {
		return
	}
	cb.formStage.Checkout()
	if cb.pathField != nil && strings.TrimSpace(cb.pathField.Value) != "" && strings.TrimSpace(cb.pathField.Value) != cb.stager.nativeDirInput {
		cb.stager.handleOpenNativePath(cb.pathField.Value)
		return
	}

	authorName := ""
	if cb.authorNameField != nil {
		authorName = cb.authorNameField.Value
	}
	authorEmail := ""
	if cb.authorMailField != nil {
		authorEmail = cb.authorMailField.Value
	}
	msg := ""
	if cb.messageField != nil {
		msg = cb.messageField.Value
	}
	autoStage := false
	if cb.autoStageBox != nil {
		autoStage = cb.autoStageBox.Value
	}

	cb.stager.handleCommit(authorName, authorEmail, msg, autoStage)
}

func (stager *Stager) uxForm() {
	stager.formStage.Reset()

	repos := stager.stage.GetInstancesSorted[*Repository]()
	if len(repos) == 0 {
		stager.formStage.Commit()
		return
	}
	repo := repos[0]
	supportsPicker := stager.provider != nil && stager.provider.SupportsInteractivePicker()
	hideNativePathControls := supportsPicker || (stager.isEmbedded && stager.embeddedCfg.HideDirectoryOpen && repo.RepoState != RepoStateNoDirectory)

	switch repo.RepoState {
	case RepoStateNoDirectory:
		if !supportsPicker {
			fg := (&form.FormGroup{
				Name:      "open-native-dir",
				Label:     "Open Local Directory",
				TypeLabel: "Native Server Mode",
			}).Stage(stager.formStage)
			stager.appendNativeRecentSelectIfAny(fg)
			pathField := appendStringFormField(
				stager.formStage,
				fg,
				"directory-path",
				"Local Directory Path",
				"/path/to/git/directory",
				stager.nativeDirInput,
				false,
				0,
				false,
			)
			fg.OnSave = &nativeOpenPathSaveCallback{
				stager:    stager,
				formStage: stager.formStage,
				pathField: pathField,
			}
		} else {
			fg := (&form.FormGroup{
				Name:             "welcome-info",
				Label:            "No Folder Connected",
				TypeLabel:        "Click 'Open Folder' on the left",
				HideSubmitButton: true,
			}).Stage(stager.formStage)
			_ = appendStringFormField(
				stager.formStage,
				fg,
				"hint",
				"Status",
				"",
				"Waiting for folder selection via showDirectoryPicker...",
				false,
				0,
				true,
			)
		}

	case RepoStateUninitialized:
		if supportsPicker {
			fg := (&form.FormGroup{
				Name:      "prepare-git-folder-form",
				Label:     "Create 'git' Folder",
				TypeLabel: fmt.Sprintf("%s/ (%d files)", repo.Name, repo.TotalFilesCount),
			}).Stage(stager.formStage)
			branchField := appendStringFormField(
				stager.formStage,
				fg,
				"default-branch",
				"Initial Branch Name (Submit to create 'git/' folder)",
				"main",
				stager.defaultBranch,
				false,
				0,
				false,
			)
			hintText := "1. Click Create 'git' Folder (or Submit)\n2. Rename 'git' to '.git' in your file manager\n3. Click Refresh"
			if stager.hasPreparedGitDir {
				hintText = "'git/' folder is created on disk.\nRename 'git' to '.git' in your file manager, then click Refresh."
			}
			_ = appendStringFormField(
				stager.formStage,
				fg,
				"init-hint",
				"Steps (no Git CLI needed)",
				"",
				hintText,
				true,
				85,
				true,
			)
			fg.OnSave = &prepareGitFolderFormSaveCallback{
				stager:      stager,
				formStage:   stager.formStage,
				branchField: branchField,
			}
			break
		}
		fg := (&form.FormGroup{
			Name:      "init-repo-form",
			Label:     "Initialize Git Repo",
			TypeLabel: fmt.Sprintf("%s/ (%d files)", repo.Name, repo.TotalFilesCount),
		}).Stage(stager.formStage)

		var pathField *form.FormFieldString
		if !hideNativePathControls {
			stager.appendNativeRecentSelectIfAny(fg)
			pathField = appendStringFormField(
				stager.formStage,
				fg,
				"directory-path",
				"Local Directory Path",
				"/path/to/directory",
				stager.nativeDirInput,
				false,
				0,
				false,
			)
			form.AppendDivider(stager.formStage, fg)
		}

		branchField := appendStringFormField(
			stager.formStage,
			fg,
			"default-branch",
			"Initial Branch Name (Submit to git init)",
			"main",
			stager.defaultBranch,
			false,
			0,
			false,
		)
		fg.OnSave = &initRepoFormSaveCallback{
			stager:      stager,
			formStage:   stager.formStage,
			branchField: branchField,
			pathField:   pathField,
		}

	case RepoStateReady:
		summaryLabel := fmt.Sprintf("%d staged, %d unstaged", len(repo.StagedFiles), len(repo.UnstagedFiles))
		fg := (&form.FormGroup{
			Name:      "commit-form",
			Label:     "Commit Changes",
			TypeLabel: summaryLabel,
		}).Stage(stager.formStage)

		var pathField *form.FormFieldString
		if !hideNativePathControls {
			stager.appendNativeRecentSelectIfAny(fg)
			pathField = appendStringFormField(
				stager.formStage,
				fg,
				"directory-path",
				"Active Directory Path",
				"/path/to/directory",
				stager.nativeDirInput,
				false,
				0,
				false,
			)
			form.AppendDivider(stager.formStage, fg)
		}

		autoStageBox := appendLiveCheckBoxField(
			stager.formStage,
			fg,
			"Stage all changes before commit",
			repo.AutoStageAll,
			func(newVal bool) {
				stager.mu.Lock()
				defer stager.mu.Unlock()
				r := stager.ensureRepositoryObjectLocked()
				r.AutoStageAll = newVal
				stager.uxButtons()
			},
		)

		msgField := appendStringFormField(
			stager.formStage,
			fg,
			"commit-message",
			"Commit Message (Submit to Commit)",
			"Describe your changes...",
			repo.CommitMessage,
			true,
			130,
			false,
		)

		form.AppendDivider(stager.formStage, fg)

		authorNameField := appendStringFormField(
			stager.formStage,
			fg,
			"author-name",
			"Author Name",
			"Jane Doe",
			repo.AuthorName,
			false,
			0,
			false,
		)

		authorMailField := appendStringFormField(
			stager.formStage,
			fg,
			"author-email",
			"Author Email",
			"jane@example.com",
			repo.AuthorEmail,
			false,
			0,
			false,
		)

		fg.OnSave = &commitFormSaveCallback{
			stager:          stager,
			formStage:       stager.formStage,
			authorNameField: authorNameField,
			authorMailField: authorMailField,
			messageField:    msgField,
			autoStageBox:    autoStageBox,
			pathField:       pathField,
		}
	}

	stager.formStage.Commit()
}

func appendStringFormField(
	formStage *form.Stage,
	fg *form.FormGroup,
	name string,
	label string,
	placeholder string,
	value string,
	isTextArea bool,
	heightPx int,
	disabled bool,
) *form.FormFieldString {
	div := (&form.FormDiv{
		Name: name + "-div",
	}).Stage(formStage)
	fg.FormDivs = append(fg.FormDivs, div)

	strField := (&form.FormFieldString{
		Name:       name,
		Value:      value,
		IsTextArea: isTextArea,
	}).Stage(formStage)

	ff := (&form.FormField{
		Name:             name,
		Label:            label,
		Placeholder:      placeholder,
		FormFieldString:  strField,
		IsDisabled:       disabled,
		HasBespokeHeight: heightPx > 0,
		BespokeHeightPx:  heightPx,
	}).Stage(formStage)
	div.FormFields = append(div.FormFields, ff)
	return strField
}

func (stager *Stager) appendNativeRecentSelectIfAny(fg *form.FormGroup) {
	if stager.provider == nil || stager.provider.SupportsInteractivePicker() {
		return
	}
	recent := stager.provider.RecentDirectories()
	if len(recent) == 0 {
		return
	}
	options := make([]string, 0, len(recent))
	current := ""
	activeID := stager.provider.ActiveDirectoryID()
	for _, r := range recent {
		p := r.Path
		if p == "" {
			p = r.ID
		}
		if p == "" {
			continue
		}
		options = append(options, p)
		if activeID != "" && (r.ID == activeID || p == activeID) {
			current = p
		}
	}
	if len(options) == 0 {
		return
	}
	selField := form.AppendSelect(
		stager.formStage,
		fg,
		"recent-directories",
		"Recent Directories",
		options,
		current,
		func(selected string) {
			if strings.TrimSpace(selected) != "" {
				stager.handleOpenRecentDirectory(selected)
			}
		},
	)
	if selField != nil && selField.FormFieldSelect != nil {
		selField.FormFieldSelect.CanBeEmpty = true
	}
}

type liveBoolCheckBoxProxy struct {
	cb       *form.CheckBox
	onChange func(bool)
}

func (p *liveBoolCheckBoxProxy) Updated() {
	if p.cb != nil && p.onChange != nil {
		p.onChange(p.cb.Value)
	}
}

func appendLiveCheckBoxField(
	formStage *form.Stage,
	fg *form.FormGroup,
	label string,
	value bool,
	onChange func(bool),
) *form.CheckBox {
	div := (&form.FormDiv{
		Name: label + "-div",
	}).Stage(formStage)
	fg.FormDivs = append(fg.FormDivs, div)

	cb := (&form.CheckBox{
		Name:         label,
		Value:        value,
		IsLiveUpdate: true,
	}).Stage(formStage)
	cb.Proxy = &liveBoolCheckBoxProxy{
		cb:       cb,
		onChange: onChange,
	}
	div.CheckBoxs = append(div.CheckBoxs, cb)
	return cb
}

package models

import (
	"fmt"
	"strings"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func (stager *Stager) createViews() {
	stager.splitStage.Reset()

	repo := stager.ensureRepositoryObjectLocked()
	(&split.Title{
		Name: stager.computeTabTitle(repo),
	}).Stage(stager.splitStage)

	stager.splitStage.StageBranch(&split.View{
		Name:           "Git Explorer",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Name:             "Git Explorer Main",
				ShowNameInHeader: false,
				Size:             100,
				AsSplit: &split.AsSplit{
					Name:      "git-main-horizontal",
					Direction: split.Horizontal,
					AsSplitAreas: []*split.AsSplitArea{
						{
							Name:             "Sidebar",
							ShowNameInHeader: false,
							Size:             28,
							AsSplit: &split.AsSplit{
								Name:      "git-sidebar-vertical",
								Direction: split.Vertical,
								AsSplitAreas: []*split.AsSplitArea{
									{
										Name:             "Actions",
										ShowNameInHeader: false,
										Size:             30,
										Button: &split.Button{
											Name:      buttonStackName,
											StackName: buttonStackName,
										},
									},
									{
										Name:             "Repository Tree",
										ShowNameInHeader: false,
										Size:             70,
										Tree: &split.Tree{
											Name:      treeStackName,
											StackName: treeStackName,
										},
									},
								},
							},
						},
						{
							Name:             "Diff & History Inspector",
							ShowNameInHeader: false,
							Size:             48,
							Markdown: &split.Markdown{
								Name:      markdownStackName,
								StackName: markdownStackName,
							},
						},
						{
							Name:             "Commit & Repository Controls",
							ShowNameInHeader: false,
							Size:             24,
							Form: &split.Form{
								Name:      formStackName,
								StackName: formStackName,
							},
						},
					},
				},
			},
		},
	})

	stager.splitStage.StageBranch(&split.View{
		Name: "Data Probe & Data Model",
		RootAsSplitAreas: []*split.AsSplitArea{
			{
				Split: &split.Split{
					StackName: stager.stage.GetProbeSplitStageName(),
				},
			},
		},
	})

	stager.splitStage.Commit()
}

func (stager *Stager) computeTabTitle(repo *Repository) string {
	if repo == nil || repo.RepoState == RepoStateNoDirectory {
		return "Git WASM Explorer (no folder)"
	}
	if repo.RepoState == RepoStateUninitialized {
		return fmt.Sprintf("Git WASM Explorer — %s/ (uninitialized)", repo.Name)
	}
	if repo.BranchName != "" {
		return fmt.Sprintf("Git WASM Explorer — %s/ [%s]", repo.Name, repo.BranchName)
	}
	return fmt.Sprintf("Git WASM Explorer — %s/", repo.Name)
}

func (stager *Stager) updateTabTitle() {
	if stager.splitStage == nil {
		return
	}
	repos := stager.stage.GetInstancesSorted[*Repository]()
	if len(repos) == 0 {
		return
	}
	desired := stager.computeTabTitle(repos[0])
	titles := stager.splitStage.GetInstancesSorted[*split.Title]()
	if len(titles) == 1 && titles[0].Name == desired {
		return
	}
	for _, t := range titles {
		t.Name = desired
	}
	stager.splitStage.Commit()
}

func (stager *Stager) uxButtons() {
	stager.buttonStage.Reset()

	repos := stager.stage.GetInstancesSorted[*Repository]()
	var repo *Repository
	if len(repos) > 0 {
		repo = repos[0]
	}

	hasDir := repo != nil && repo.RepoState != RepoStateNoDirectory
	supportsPicker := stager.provider != nil && stager.provider.SupportsInteractivePicker()

	dirGroup := &button.Group{
		Name:       "Directory",
		Percentage: 100,
		NbColumns:  2,
	}

	openLabel := "Open Folder"
	openTooltip := "Select a local directory via browser File System Access API"
	if !supportsPicker {
		openTooltip = "In native server mode, enter a local directory path in the right-hand panel (or reload active path)"
	}

	dirGroup.Buttons = append(dirGroup.Buttons, &button.Button{
		Name:                "open-folder",
		Label:               openLabel,
		Icon:                "folder_open",
		Color:               button.MatButtonPaletteTypePrimary,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceFilled,
		HasToolTip:          true,
		ToolTipText:         openTooltip,
		ToolTipPosition:     button.Below,
		OnClick: func() {
			stager.handleOpenDirectoryClick()
		},
	})

	dirGroup.Buttons = append(dirGroup.Buttons, &button.Button{
		Name:                "refresh-folder",
		Label:               "Refresh",
		Icon:                "refresh",
		IsDisabled:          !hasDir,
		Color:               button.MatButtonPaletteTypePrimary,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceOutlined,
		HasToolTip:          true,
		ToolTipText:         "Re-scan directory files from disk to pick up external edits",
		ToolTipPosition:     button.Below,
		OnClick: func() {
			stager.handleRefreshDirectoryClick()
		},
	})

	groups := []*button.Group{dirGroup}

	// In browser (WASM) mode, Chromium forbids creating `.git` directly, so offer creating
	// an initialized `git/` folder in-place that the user renames to `.git`.
	if repo != nil && repo.RepoState == RepoStateUninitialized {
		if supportsPicker {
			btnLabel := "Create 'git' Folder"
			if stager.hasPreparedGitDir {
				btnLabel = "Re-create 'git' Folder"
			}
			initGroup := &button.Group{
				Name:       "Initialize",
				Percentage: 100,
				NbColumns:  1,
				Buttons: []*button.Button{
					{
						Name:                "prepare-git-folder",
						Label:               btnLabel,
						Icon:                "create_new_folder",
						Color:               button.MatButtonPaletteTypeAccent,
						MatButtonType:       button.MatButtonTypeBasic,
						MatButtonAppearance: button.MatButtonAppearanceFilled,
						HasToolTip:          true,
						ToolTipText:         "Create an initialized 'git/' folder in this directory, then rename it to '.git' and click Refresh",
						ToolTipPosition:     button.Below,
						OnClick: func() {
							stager.handlePrepareGitFolder(stager.defaultBranch)
						},
					},
				},
			}
			groups = append(groups, initGroup)
		} else {
			initGroup := &button.Group{
				Name:       "Initialize",
				Percentage: 100,
				NbColumns:  1,
				Buttons: []*button.Button{
					{
						Name:                "init-git-repo",
						Label:               "Initialize Git Repository (git init)",
						Icon:                "create_new_folder",
						Color:               button.MatButtonPaletteTypeAccent,
						MatButtonType:       button.MatButtonTypeBasic,
						MatButtonAppearance: button.MatButtonAppearanceFilled,
						HasToolTip:          true,
						ToolTipText:         "Create a new .git repository on branch 'main' inside this folder",
						ToolTipPosition:     button.Below,
						OnClick: func() {
							stager.handleInitRepo(stager.defaultBranch)
						},
					},
				},
			}
			groups = append(groups, initGroup)
		}
	}

	if repo != nil && repo.RepoState == RepoStateReady {
		stageGroup := &button.Group{
			Name:       "Staging",
			Percentage: 100,
			NbColumns:  2,
			Buttons: []*button.Button{
				{
					Name:                "stage-all",
					Label:               "Stage All",
					Icon:                "done_all",
					IsDisabled:          len(repo.UnstagedFiles) == 0,
					Color:               button.MatButtonPaletteTypePrimary,
					MatButtonType:       button.MatButtonTypeBasic,
					MatButtonAppearance: button.MatButtonAppearanceTonal,
					HasToolTip:          true,
					ToolTipText:         "Stage all modified, added, and deleted working-tree files",
					ToolTipPosition:     button.Below,
					OnClick: func() {
						stager.handleStageAll()
					},
				},
				{
					Name:                "unstage-all",
					Label:               "Unstage All",
					Icon:                "remove_done",
					IsDisabled:          len(repo.StagedFiles) == 0,
					Color:               button.MatButtonPaletteTypePrimary,
					MatButtonType:       button.MatButtonTypeBasic,
					MatButtonAppearance: button.MatButtonAppearanceOutlined,
					HasToolTip:          true,
					ToolTipText:         "Reset the Git staging index back to HEAD without losing file edits",
					ToolTipPosition:     button.Below,
					OnClick: func() {
						stager.handleUnstageAll()
					},
				},
			},
		}
		groups = append(groups, stageGroup)

		canAutoCommit := len(repo.StagedFiles) > 0 || (repo.AutoStageAll && len(repo.UnstagedFiles) > 0)
		autoCommitTooltip := "No pending changes to commit"
		if !canAutoCommit && len(repo.UnstagedFiles) > 0 && !repo.AutoStageAll {
			autoCommitTooltip = "No staged files — stage files first or enable 'Stage all changes before commit'"
		} else if canAutoCommit {
			if preview, err := stager.engine.GenerateCommitMessage(repo.AutoStageAll); err == nil && preview != "" {
				subject := preview
				if nl := strings.IndexByte(subject, '\n'); nl >= 0 {
					subject = strings.TrimSpace(subject[:nl])
				}
				autoCommitTooltip = fmt.Sprintf("Auto-generate message & commit immediately: %s", subject)
			} else {
				autoCommitTooltip = "Auto-generate a descriptive commit message from pending changes and commit immediately"
			}
		}

		commitGroup := &button.Group{
			Name:      "Commit",
			NbColumns: 1,
			Buttons: []*button.Button{
				{
					Name:                "auto-commit",
					Label:               "Auto Commit",
					Icon:                "bolt",
					IsDisabled:          !canAutoCommit,
					Color:               button.MatButtonPaletteTypeAccent,
					MatButtonType:       button.MatButtonTypeBasic,
					MatButtonAppearance: button.MatButtonAppearanceFilled,
					HasToolTip:          true,
					ToolTipText:         autoCommitTooltip,
					ToolTipPosition:     button.Below,
					OnClick: func() {
						stager.handleAutoCommit()
					},
				},
			},
		}
		groups = append(groups, commitGroup)
	}

	if len(groups) > 0 {
		pct := 100.0 / float64(len(groups))
		for _, g := range groups {
			g.Percentage = pct
		}
	}

	stager.buttonStage.StageBranch(&button.Layout{
		Name:   "Git Actions",
		Groups: groups,
	})
	stager.buttonStage.Commit()
}

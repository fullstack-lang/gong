package models

import (
	"fmt"
	"path/filepath"

	"github.com/fullstack-lang/gong/app/git/go/fsbridge"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

const selectedNodeBgColor = "#e3f2fd"

func (stager *Stager) uxTree() {
	stager.treeStage.Reset()

	treeInstance := &tree.Tree{
		Name:       "Git Repository",
		HaveSearch: true,
	}

	repos := stager.stage.GetInstancesSorted[*Repository]()
	if len(repos) == 0 {
		stager.treeStage.StageBranch(treeInstance)
		stager.treeStage.Commit()
		return
	}
	repo := repos[0]

	switch repo.RepoState {
	case RepoStateNoDirectory:
		if stager.isEmbedded && stager.embeddedCfg.HideDirectoryOpen {
			msg := "Connect local directory path on the right to inspect Git repository"
			if stager.provider != nil && stager.provider.SupportsInteractivePicker() {
				msg = "Waiting for loaded DSM directory handle..."
			}
			emptyNode := &tree.Node{
				Name:                 msg,
				IsWithPreceedingIcon: true,
				PreceedingIcon:       "folder_off",
			}
			treeInstance.RootNodes = append(treeInstance.RootNodes, emptyNode)
		} else {
			emptyNode := &tree.Node{
				Name:                 "No folder opened — click 'Open Folder'",
				IsWithPreceedingIcon: true,
				PreceedingIcon:       "folder_off",
				IsNodeClickable:      true,
				OnClick: func(_ *tree.Node) {
					stager.handleOpenDirectoryClick()
				},
			}
			treeInstance.RootNodes = append(treeInstance.RootNodes, emptyNode)
		}

	case RepoStateUninitialized:
		supportsPicker := stager.provider != nil && stager.provider.SupportsInteractivePicker()
		uninitNode := &tree.Node{
			Name:                 fmt.Sprintf("%s/ (not a Git repo — %d files)", repo.Name, repo.TotalFilesCount),
			IsExpanded:           true,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       "warning",
			BackgroundColor:      selectedNodeBgColor,
			OnClick: func(_ *tree.Node) {
				stager.mu.Lock()
				repo.SelectionKind = SelectionOverview
				repo.SelectedKey = ""
				stager.stage.Commit()
				stager.mu.Unlock()
			},
			Buttons: []*tree.Button{
				{
					Name:            "tree-init-repo",
					Icon:            "add_circle",
					HasToolTip:      true,
					ToolTipText:     "Initialize Git repository (git init)",
					ToolTipPosition: tree.Below,
					OnClick: func() {
						stager.handleInitRepo(stager.defaultBranch)
					},
				},
			},
		}
		if supportsPicker {
			// Chromium blocks creating `.git`, so create `git/` in-place for the user to rename to `.git`.
			uninitNode.Buttons = []*tree.Button{
				{
					Name:            "tree-prepare-git-folder",
					Icon:            "create_new_folder",
					HasToolTip:      true,
					ToolTipText:     "Create 'git/' folder (then rename it to '.git' and click Refresh)",
					ToolTipPosition: tree.Below,
					OnClick: func() {
						stager.handlePrepareGitFolder(stager.defaultBranch)
					},
				},
			}
		}
		treeInstance.RootNodes = append(treeInstance.RootNodes, uninitNode)

	case RepoStateReady:
		branchBadge := repo.BranchName
		if branchBadge == "" {
			branchBadge = "HEAD"
		}
		if repo.HeadShortHash != "" {
			branchBadge = fmt.Sprintf("%s @ %s", branchBadge, repo.HeadShortHash)
		} else {
			branchBadge = fmt.Sprintf("%s (unborn)", branchBadge)
		}

		rootBg := ""
		if repo.SelectionKind == SelectionOverview {
			rootBg = selectedNodeBgColor
		}
		repoRootNode := &tree.Node{
			Name:                 fmt.Sprintf("%s/  [%s]", repo.Name, branchBadge),
			IsExpanded:           true,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       "account_tree",
			BackgroundColor:      rootBg,
			OnClick: func(_ *tree.Node) {
				stager.mu.Lock()
				repo.SelectionKind = SelectionOverview
				repo.SelectedKey = ""
				stager.stage.Commit()
				stager.mu.Unlock()
			},
		}
		treeInstance.RootNodes = append(treeInstance.RootNodes, repoRootNode)

		// 1. Staged Changes folder
		stagedBg := ""
		if repo.SelectionKind == SelectionStagedAll {
			stagedBg = selectedNodeBgColor
		}
		stagedFolder := &tree.Node{
			Name:                 fmt.Sprintf("Staged Changes (%d)", len(repo.StagedFiles)),
			IsExpanded:           repo.IsStagedNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       "task_alt",
			BackgroundColor:      stagedBg,
			OnIsExpandedChange: func(expanded bool) {
				stager.mu.Lock()
				repo.IsStagedNodeExpanded = expanded
				stager.stage.Commit()
				stager.mu.Unlock()
			},
			OnClick: func(_ *tree.Node) {
				stager.mu.Lock()
				repo.SelectionKind = SelectionStagedAll
				repo.SelectedKey = ""
				stager.stage.Commit()
				stager.mu.Unlock()
			},
		}
		for _, sf := range repo.StagedFiles {
			fileRef := sf
			selKey := fileSelectionKey(FileAreaStaged, fileRef.FilePath)
			nodeBg := ""
			if repo.SelectionKind == SelectionFile && repo.SelectedKey == selKey {
				nodeBg = selectedNodeBgColor
			}
			fNode := &tree.Node{
				Name:                    formatFileNodeLabel(fileRef),
				IsWithPrefix:            true,
				Prefix:                  fmt.Sprintf("[%s]", fileRef.StatusCode),
				IsNodeClickable:         true,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          iconForStatusCode(fileRef.StatusCode),
				BackgroundColor:         nodeBg,
				HasCheckboxButton:       true,
				IsChecked:               true,
				CheckboxHasToolTip:      true,
				CheckboxToolTipText:     "Uncheck to unstage file",
				CheckboxToolTipPosition: tree.Right,
				OnIsCheckedChanged: func(checked bool) {
					if !checked {
						stager.handleUnstageFile(fileRef.FilePath)
					}
				},
				OnClick: func(_ *tree.Node) {
					stager.mu.Lock()
					repo.SelectionKind = SelectionFile
					repo.SelectedKey = selKey
					stager.stage.Commit()
					stager.mu.Unlock()
				},
			}
			stagedFolder.Children = append(stagedFolder.Children, fNode)
		}
		repoRootNode.Children = append(repoRootNode.Children, stagedFolder)

		// 2. Unstaged / Working Tree Changes folder
		unstagedBg := ""
		if repo.SelectionKind == SelectionUnstagedAll {
			unstagedBg = selectedNodeBgColor
		}
		unstagedFolder := &tree.Node{
			Name:                 fmt.Sprintf("Working Tree Changes (%d)", len(repo.UnstagedFiles)),
			IsExpanded:           repo.IsUnstagedNodeExpanded,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       "edit_note",
			BackgroundColor:      unstagedBg,
			OnIsExpandedChange: func(expanded bool) {
				stager.mu.Lock()
				repo.IsUnstagedNodeExpanded = expanded
				stager.stage.Commit()
				stager.mu.Unlock()
			},
			OnClick: func(_ *tree.Node) {
				stager.mu.Lock()
				repo.SelectionKind = SelectionUnstagedAll
				repo.SelectedKey = ""
				stager.stage.Commit()
				stager.mu.Unlock()
			},
		}
		for _, uf := range repo.UnstagedFiles {
			fileRef := uf
			selKey := fileSelectionKey(FileAreaUnstaged, fileRef.FilePath)
			nodeBg := ""
			if repo.SelectionKind == SelectionFile && repo.SelectedKey == selKey {
				nodeBg = selectedNodeBgColor
			}
			discardTip := "Restore file from Git index (discard unstaged edits)"
			if fileRef.StatusCode == "?" {
				discardTip = "Delete untracked file from directory"
			}
			fNode := &tree.Node{
				Name:                    formatFileNodeLabel(fileRef),
				IsWithPrefix:            true,
				Prefix:                  fmt.Sprintf("[%s]", fileRef.StatusCode),
				IsNodeClickable:         true,
				IsWithPreceedingIcon:    true,
				PreceedingIcon:          iconForStatusCode(fileRef.StatusCode),
				BackgroundColor:         nodeBg,
				HasCheckboxButton:       true,
				IsChecked:               false,
				CheckboxHasToolTip:      true,
				CheckboxToolTipText:     "Check to stage file for commit",
				CheckboxToolTipPosition: tree.Right,
				OnIsCheckedChanged: func(checked bool) {
					if checked {
						stager.handleStageFile(fileRef.FilePath)
					}
				},
				OnClick: func(_ *tree.Node) {
					stager.mu.Lock()
					repo.SelectionKind = SelectionFile
					repo.SelectedKey = selKey
					stager.stage.Commit()
					stager.mu.Unlock()
				},
				Buttons: []*tree.Button{
					{
						Name:            "discard-" + fileRef.FilePath,
						Icon:            "undo",
						HasToolTip:      true,
						ToolTipText:     discardTip,
						ToolTipPosition: tree.Left,
						OnClick: func() {
							stager.handleDiscardFile(fileRef.FilePath)
						},
					},
				},
			}
			unstagedFolder.Children = append(unstagedFolder.Children, fNode)
		}
		repoRootNode.Children = append(repoRootNode.Children, unstagedFolder)

		// 3. Commit History folder
		commitsFolder := &tree.Node{
			Name:                 fmt.Sprintf("Commit History (%d)", len(repo.Commits)),
			IsExpanded:           repo.IsCommitsNodeExpanded,
			IsNodeClickable:      false,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       "history",
			OnIsExpandedChange: func(expanded bool) {
				stager.mu.Lock()
				repo.IsCommitsNodeExpanded = expanded
				stager.stage.Commit()
				stager.mu.Unlock()
			},
		}
		for _, c := range repo.Commits {
			commitRef := c
			nodeBg := ""
			if repo.SelectionKind == SelectionCommit && repo.SelectedKey == commitRef.Hash {
				nodeBg = selectedNodeBgColor
			}
			dateStr := ""
			if !commitRef.CommittedAt.IsZero() {
				dateStr = commitRef.CommittedAt.Format("2006-01-02 15:04")
			}
			cNode := &tree.Node{
				Name:                 fmt.Sprintf("%s — %s (%s)", commitRef.Subject, commitRef.AuthorName, dateStr),
				IsWithPrefix:         true,
				Prefix:               commitRef.ShortHash,
				IsNodeClickable:      true,
				IsWithPreceedingIcon: true,
				PreceedingIcon:       "commit",
				BackgroundColor:      nodeBg,
				OnClick: func(_ *tree.Node) {
					stager.mu.Lock()
					repo.SelectionKind = SelectionCommit
					repo.SelectedKey = commitRef.Hash
					stager.stage.Commit()
					stager.mu.Unlock()
				},
			}
			commitsFolder.Children = append(commitsFolder.Children, cNode)
		}
		repoRootNode.Children = append(repoRootNode.Children, commitsFolder)
	}

	if !(stager.isEmbedded && stager.embeddedCfg.HideDirectoryOpen) {
		stager.appendRecentDirectoriesNode(treeInstance)
	}

	stager.treeStage.StageBranch(treeInstance)
	stager.treeStage.Commit()
}

func (stager *Stager) appendRecentDirectoriesNode(treeInstance *tree.Tree) {
	if stager.provider == nil {
		return
	}
	recent := stager.provider.RecentDirectories()
	if len(recent) == 0 {
		return
	}

	activeID := stager.provider.ActiveDirectoryID()
	supportsPicker := stager.provider.SupportsInteractivePicker()

	nameCounts := make(map[string]int, len(recent))
	for _, r := range recent {
		nameCounts[r.Name]++
	}

	recentFolder := &tree.Node{
		Name:                 fmt.Sprintf("Recent Folders (%d)", len(recent)),
		IsExpanded:           stager.isRecentNodeExpanded,
		IsNodeClickable:      false,
		IsWithPreceedingIcon: true,
		PreceedingIcon:       "history",
		OnIsExpandedChange: func(expanded bool) {
			stager.mu.Lock()
			defer stager.mu.Unlock()
			stager.isRecentNodeExpanded = expanded
			stager.uxTree()
		},
		Buttons: []*tree.Button{
			{
				Name:            "clear-recent-folders",
				Icon:            "delete_sweep",
				HasToolTip:      true,
				ToolTipText:     "Clear recent folders list",
				ToolTipPosition: tree.Left,
				OnClick: func() {
					stager.handleClearRecentDirectories()
				},
			},
		},
	}

	for _, entry := range recent {
		entryRef := entry
		isActive := activeID != "" && entryRef.ID == activeID

		label := entryRef.Name + "/"
		if !supportsPicker && entryRef.Path != "" && nameCounts[entryRef.Name] > 1 {
			parent := filepath.Base(filepath.Dir(entryRef.Path))
			if parent != "" && parent != "." && parent != string(filepath.Separator) {
				label = parent + "/" + entryRef.Name + "/"
			}
		}
		if isActive {
			label += " (current)"
		}

		icon := "folder"
		bg := ""
		if isActive {
			icon = "folder_open"
		}

		tip := formatRecentFolderTooltip(entryRef, supportsPicker)

		rNode := &tree.Node{
			Name:                 label,
			IsNodeClickable:      true,
			IsWithPreceedingIcon: true,
			PreceedingIcon:       icon,
			BackgroundColor:      bg,
			HasToolTip:           true,
			ToolTipText:          tip,
			ToolTipPosition:      tree.Right,
			OnClick: func(_ *tree.Node) {
				stager.handleOpenRecentDirectory(entryRef.ID)
			},
			Buttons: []*tree.Button{
				{
					Name:            "forget-recent-" + entryRef.ID,
					Icon:            "close",
					HasToolTip:      true,
					ToolTipText:     "Remove from recent folders",
					ToolTipPosition: tree.Left,
					OnClick: func() {
						stager.handleForgetRecentDirectory(entryRef.ID)
					},
				},
			},
		}
		recentFolder.Children = append(recentFolder.Children, rNode)
	}

	treeInstance.RootNodes = append(treeInstance.RootNodes, recentFolder)
}

func formatRecentFolderTooltip(entry fsbridge.RecentDirectory, supportsPicker bool) string {
	target := entry.Name + "/"
	if !supportsPicker && entry.Path != "" {
		target = entry.Path
	}
	if !entry.AccessedAt.IsZero() {
		return fmt.Sprintf("Folder %s — last accessed %s", target, entry.AccessedAt.Local().Format("2006-01-02 15:04"))
	}
	return fmt.Sprintf("Open folder %s", target)
}

func formatFileNodeLabel(f *FileStatus) string {
	if f.IsBinary {
		return fmt.Sprintf("%s (binary)", f.FilePath)
	}
	if f.Additions == 0 && f.Deletions == 0 {
		return f.FilePath
	}
	return fmt.Sprintf("%s (+%d / -%d)", f.FilePath, f.Additions, f.Deletions)
}

func iconForStatusCode(code string) string {
	switch code {
	case "A", "?":
		return "note_add"
	case "D":
		return "delete_outline"
	case "R":
		return "drive_file_rename_outline"
	default:
		return "description"
	}
}

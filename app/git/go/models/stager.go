package models

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fullstack-lang/gong/app/git/go/fsbridge"
	"github.com/fullstack-lang/gong/app/git/go/gitengine"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"

	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	markdown_stack "github.com/fullstack-lang/gong/lib/markdown/go/stack"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"
)

const (
	defaultButtonStackName   = "git-buttons"
	defaultTreeStackName     = "git-tree"
	defaultMarkdownStackName = "git-markdown"
	defaultFormStackName     = "git-form"
)

// EmbeddedConfig configures an embedded Git Explorer Stager hosted inside a parent DSM application.
type EmbeddedConfig struct {
	StackPrefix       string
	HideDirectoryOpen bool
	BackButtonLabel   string
	OnBackToHost      func()
	HasUnsyncedHost   func() bool
	OnSyncHostToDisk  func() (map[string][]byte, error)
	OnWorktreeDiscard func(worktreeGoFiles map[string][]byte)
}

type Stager struct {
	mu sync.Mutex

	stage      *Stage
	splitStage *split.Stage
	probeForm  ProbeIF

	buttonStage   *button.Stage
	treeStage     *tree.Stage
	markdownStage *markdown.Stage
	formStage     *form.Stage

	buttonStackName   string
	treeStackName     string
	markdownStackName string
	formStackName     string

	isEmbedded  bool
	embeddedCfg EmbeddedConfig

	engine   *gitengine.Engine
	provider fsbridge.Provider

	nativeDirInput       string
	defaultBranch        string
	hasPreparedGitDir    bool
	isRecentNodeExpanded bool
	isBusy               bool
}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) *Stager {
	return NewStagerWithProvider(r, stage, probeForm, fsbridge.NewDefaultProvider(""))
}

func NewStagerWithProvider(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	provider fsbridge.Provider,
) *Stager {
	return newStagerWithProvider(r, stage, probeForm, provider, false, EmbeddedConfig{})
}

func NewEmbeddedStagerWithProvider(
	r *http.ServeMux,
	stage *Stage,
	provider fsbridge.Provider,
	cfg EmbeddedConfig,
) *Stager {
	return newStagerWithProvider(r, stage, nil, provider, true, cfg)
}

func newStagerWithProvider(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	provider fsbridge.Provider,
	embedded bool,
	cfg EmbeddedConfig,
) *Stager {
	btnStack := defaultButtonStackName
	trStack := defaultTreeStackName
	mdStack := defaultMarkdownStackName
	fmStack := defaultFormStackName
	if embedded {
		prefix := strings.TrimSpace(cfg.StackPrefix)
		if prefix == "" {
			prefix = "embedded-git"
		}
		btnStack = prefix + "-buttons"
		trStack = prefix + "-tree"
		mdStack = prefix + "-markdown"
		fmStack = prefix + "-form"
	}

	stager := &Stager{
		stage:                stage,
		probeForm:            probeForm,
		buttonStackName:      btnStack,
		treeStackName:        trStack,
		markdownStackName:    mdStack,
		formStackName:        fmStack,
		isEmbedded:           embedded,
		embeddedCfg:          cfg,
		engine:               gitengine.NewEngine(),
		provider:             provider,
		defaultBranch:        "main",
		isRecentNodeExpanded: true,
	}
	if provider != nil && !provider.SupportsInteractivePicker() {
		if activePath := provider.ActiveDirectoryID(); activePath != "" {
			stager.nativeDirInput = activePath
		} else if recent := provider.RecentDirectories(); len(recent) > 0 && recent[0].Path != "" {
			stager.nativeDirInput = recent[0].Path
		}
	}

	withSubProbes := !embedded
	if !embedded {
		stager.splitStage = split_stack.NewStack(r, "", "", "", "", false, false).Stage
	}
	stager.buttonStage = button_stack.NewStack(r, stager.buttonStackName, "", "", "", true, withSubProbes).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.treeStackName, "", "", "", true, withSubProbes).Stage
	stager.markdownStage = markdown_stack.NewStack(r, stager.markdownStackName, "", "", "", true, withSubProbes).Stage
	stager.formStage = form_stack.NewStack(r, stager.formStackName, "", "", "", true, withSubProbes).Stage

	stager.ensureRepositoryObjectLocked()
	if !embedded {
		stager.createViews()
	}

	stager.stage.RegisterAfterCommit(func(*Stage) {
		stager.refreshViews()
	})

	if provider != nil {
		provider.SetOnRecentDirectoriesChanged(func() {
			stager.mu.Lock()
			defer stager.mu.Unlock()
			stager.refreshViews()
		})
	}

	stager.refreshViews()
	return stager
}

// RefreshViews refreshes all Git UI sub-stages (buttons, tree, markdown, form).
func (stager *Stager) RefreshViews() {
	stager.mu.Lock()
	defer stager.mu.Unlock()
	stager.refreshViews()
}

// SetAndLoadNativeDirectory opens dirPath on native OS mode (or refreshes if already active).
func (stager *Stager) SetAndLoadNativeDirectory(dirPath string) {
	cleaned := strings.TrimSpace(dirPath)
	if cleaned == "" || stager.provider == nil {
		return
	}
	if abs, err := filepath.Abs(cleaned); err == nil {
		if stager.provider.HasActiveDirectory() && stager.provider.ActiveDirectoryID() == abs {
			stager.handleRefreshDirectoryClick()
			return
		}
	}
	stager.handleOpenNativePath(cleaned)
}

// AdoptAndLoadWasmDirectory adopts the active FileSystemDirectoryHandle stored by lib/load
// in IndexedDB for loadStackName (in WASM mode) and scans the directory into the Git engine.
func (stager *Stager) AdoptAndLoadWasmDirectory(loadStackName string, expectedDirName string) {
	if stager.provider == nil {
		return
	}
	stager.provider.AdoptLoadStageDirectory(loadStackName, expectedDirName, func(res fsbridge.DirectoryReadResult) {
		stager.handleDirectoryLoaded(res, "Opened")
	})
}

// RefreshDirectory re-scans the currently active directory from disk.
func (stager *Stager) RefreshDirectory() {
	stager.handleRefreshDirectoryClick()
}

func (stager *Stager) GetButtonStage() *button.Stage {
	return stager.buttonStage
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage
}

func (stager *Stager) GetMarkdownStage() *markdown.Stage {
	return stager.markdownStage
}

func (stager *Stager) GetFormStage() *form.Stage {
	return stager.formStage
}

func (stager *Stager) GetRepository() *Repository {
	stager.mu.Lock()
	defer stager.mu.Unlock()
	return stager.ensureRepositoryObjectLocked()
}

func (stager *Stager) ensureRepositoryObjectLocked() *Repository {
	repos := stager.stage.GetInstancesSorted[*Repository]()
	if len(repos) > 0 {
		return repos[0]
	}

	savedName, savedEmail := "", ""
	if stager.provider != nil {
		savedName, savedEmail = stager.provider.LoadAuthorPrefs()
	}
	if savedName == "" {
		savedName = "Browser User"
	}
	if savedEmail == "" {
		savedEmail = "user@browser.local"
	}

	repo := (&Repository{
		Name:                   "No directory opened",
		RepoState:              RepoStateNoDirectory,
		AuthorName:             savedName,
		AuthorEmail:            savedEmail,
		AutoStageAll:           true,
		SelectionKind:          SelectionOverview,
		IsStagedNodeExpanded:   true,
		IsUnstagedNodeExpanded: true,
		IsCommitsNodeExpanded:  true,
	}).Stage(stager.stage)
	return repo
}

func (stager *Stager) refreshViews() {
	stager.updateTabTitle()
	stager.uxButtons()
	stager.uxTree()
	stager.uxMarkdown()
	stager.uxForm()
	if stager.probeForm != nil {
		stager.probeForm.Refresh()
	}
}

func (stager *Stager) syncDomainFromEngineLocked(banner string) {
	repo := stager.ensureRepositoryObjectLocked()

	// Clear old child instances before re-populating from fresh inspection
	for _, fs := range stager.stage.GetInstancesSorted[*FileStatus]() {
		fs.Unstage(stager.stage)
	}
	for _, ce := range stager.stage.GetInstancesSorted[*CommitEntry]() {
		ce.Unstage(stager.stage)
	}
	repo.StagedFiles = nil
	repo.UnstagedFiles = nil
	repo.Commits = nil

	insp, err := stager.engine.InspectState()
	if err != nil {
		repo.StatusBanner = fmt.Sprintf("Error inspecting repository: %v", err)
		return
	}

	if !insp.HasDirectory {
		stager.hasPreparedGitDir = false
		repo.Name = "No directory opened"
		repo.RepoState = RepoStateNoDirectory
		repo.BranchName = ""
		repo.HeadShortHash = ""
		repo.TotalFilesCount = 0
		if banner != "" {
			repo.StatusBanner = banner
		}
		return
	}

	repo.Name = insp.DirName
	repo.TotalFilesCount = insp.TotalWorktreeFiles
	stager.hasPreparedGitDir = insp.HasPreparedGitDir

	if !insp.IsInitialized {
		repo.RepoState = RepoStateUninitialized
		repo.BranchName = ""
		repo.HeadShortHash = ""
		repo.SelectionKind = SelectionOverview
		repo.SelectedKey = ""
		if banner != "" {
			repo.StatusBanner = banner
		}
		return
	}

	repo.RepoState = RepoStateReady
	repo.BranchName = insp.BranchName
	repo.HeadShortHash = insp.HeadShortHash

	// Adopt .git/config user details when current values are still defaults or empty
	if insp.ConfigAuthorName != "" && (repo.AuthorName == "" || repo.AuthorName == "Browser User") {
		repo.AuthorName = insp.ConfigAuthorName
	}
	if insp.ConfigAuthorEmail != "" && (repo.AuthorEmail == "" || repo.AuthorEmail == "user@browser.local") {
		repo.AuthorEmail = insp.ConfigAuthorEmail
	}

	for _, sf := range insp.StagedFiles {
		fsObj := (&FileStatus{
			Name:        fmt.Sprintf("[Staged %s] %s", sf.StatusCode, sf.Path),
			FilePath:    sf.Path,
			Area:        FileAreaStaged,
			StatusCode:  sf.StatusCode,
			IsStaged:    true,
			IsBinary:    sf.IsBinary,
			Additions:   sf.Additions,
			Deletions:   sf.Deletions,
			UnifiedDiff: sf.UnifiedDiff,
		}).Stage(stager.stage)
		repo.StagedFiles = append(repo.StagedFiles, fsObj)
	}

	for _, uf := range insp.UnstagedFiles {
		fsObj := (&FileStatus{
			Name:        fmt.Sprintf("[Worktree %s] %s", uf.StatusCode, uf.Path),
			FilePath:    uf.Path,
			Area:        FileAreaUnstaged,
			StatusCode:  uf.StatusCode,
			IsStaged:    false,
			IsBinary:    uf.IsBinary,
			Additions:   uf.Additions,
			Deletions:   uf.Deletions,
			UnifiedDiff: uf.UnifiedDiff,
		}).Stage(stager.stage)
		repo.UnstagedFiles = append(repo.UnstagedFiles, fsObj)
	}

	for _, c := range insp.Commits {
		ceObj := (&CommitEntry{
			Name:         fmt.Sprintf("%s %s", c.ShortHash, c.Subject),
			Hash:         c.Hash,
			ShortHash:    c.ShortHash,
			Subject:      c.Subject,
			Message:      c.Message,
			AuthorName:   c.AuthorName,
			AuthorEmail:  c.AuthorEmail,
			CommittedAt:  c.CommittedAt,
			FilesChanged: c.FilesChanged,
			Additions:    c.Additions,
			Deletions:    c.Deletions,
			UnifiedPatch: c.UnifiedPatch,
		}).Stage(stager.stage)
		repo.Commits = append(repo.Commits, ceObj)
	}

	// Validate current selection still exists; fall back sensibly if it disappeared after staging/committing
	stager.ensureValidSelectionLocked(repo)

	if banner != "" {
		repo.StatusBanner = banner
	}
}

func fileSelectionKey(area FileAreaEnum, relPath string) string {
	return string(area) + ":" + relPath
}

func (stager *Stager) ensureValidSelectionLocked(repo *Repository) {
	switch repo.SelectionKind {
	case SelectionFile:
		for _, f := range repo.StagedFiles {
			if fileSelectionKey(FileAreaStaged, f.FilePath) == repo.SelectedKey {
				return
			}
		}
		for _, f := range repo.UnstagedFiles {
			if fileSelectionKey(FileAreaUnstaged, f.FilePath) == repo.SelectedKey {
				return
			}
		}
		// Check if same path moved between unstaged <-> staged
		if _, pathPart, ok := strings.Cut(repo.SelectedKey, ":"); ok && pathPart != "" {
			for _, f := range repo.StagedFiles {
				if f.FilePath == pathPart {
					repo.SelectedKey = fileSelectionKey(FileAreaStaged, f.FilePath)
					return
				}
			}
			for _, f := range repo.UnstagedFiles {
				if f.FilePath == pathPart {
					repo.SelectedKey = fileSelectionKey(FileAreaUnstaged, f.FilePath)
					return
				}
			}
		}
		repo.SelectionKind = SelectionOverview
		repo.SelectedKey = ""
	case SelectionCommit:
		for _, c := range repo.Commits {
			if c.Hash == repo.SelectedKey {
				return
			}
		}
		repo.SelectionKind = SelectionOverview
		repo.SelectedKey = ""
	}
}

// --- Action handlers ---

func (stager *Stager) handleOpenDirectoryClick() {
	if stager.provider == nil {
		return
	}
	// OpenDirectory MUST be invoked synchronously before spawning goroutines so WASM
	// preserves transient user activation for window.showDirectoryPicker().
	stager.provider.OpenDirectory(func(res fsbridge.DirectoryReadResult) {
		stager.handleDirectoryLoaded(res, "Opened")
	})
}

func (stager *Stager) handleRefreshDirectoryClick() {
	if stager.provider == nil {
		return
	}
	stager.provider.RefreshDirectory(func(res fsbridge.DirectoryReadResult) {
		stager.handleDirectoryLoaded(res, "Refreshed")
	})
}

func (stager *Stager) handleOpenNativePath(dirPath string) {
	if stager.provider == nil {
		return
	}
	stager.mu.Lock()
	stager.nativeDirInput = strings.TrimSpace(dirPath)
	stager.mu.Unlock()

	stager.provider.SetNativePath(dirPath, func(res fsbridge.DirectoryReadResult) {
		if res.Err == nil && !res.Aborted {
			if activePath := stager.provider.ActiveDirectoryID(); activePath != "" {
				stager.mu.Lock()
				stager.nativeDirInput = activePath
				stager.mu.Unlock()
			}
		}
		stager.handleDirectoryLoaded(res, "Opened")
	})
}

func (stager *Stager) handleOpenRecentDirectory(id string) {
	if stager.provider == nil || strings.TrimSpace(id) == "" {
		return
	}
	// OpenRecentDirectory MUST be invoked synchronously before spawning goroutines so WASM
	// preserves transient user activation for FileSystemDirectoryHandle.requestPermission().
	stager.provider.OpenRecentDirectory(id, func(res fsbridge.DirectoryReadResult) {
		if res.Err == nil && !res.Aborted && !stager.provider.SupportsInteractivePicker() {
			if activePath := stager.provider.ActiveDirectoryID(); activePath != "" {
				stager.mu.Lock()
				stager.nativeDirInput = activePath
				stager.mu.Unlock()
			}
		}
		stager.handleDirectoryLoaded(res, "Opened")
	})
}

func (stager *Stager) handleForgetRecentDirectory(id string) {
	if stager.provider == nil {
		return
	}
	stager.provider.ForgetRecentDirectory(id)
	stager.mu.Lock()
	defer stager.mu.Unlock()
	stager.refreshViews()
}

func (stager *Stager) handleClearRecentDirectories() {
	if stager.provider == nil {
		return
	}
	stager.provider.ClearRecentDirectories()
	stager.mu.Lock()
	defer stager.mu.Unlock()
	stager.refreshViews()
}

func (stager *Stager) handleDirectoryLoaded(res fsbridge.DirectoryReadResult, verb string) {
	if res.Aborted {
		return
	}
	stager.mu.Lock()
	defer stager.mu.Unlock()

	repo := stager.ensureRepositoryObjectLocked()
	if res.Err != nil {
		repo.StatusBanner = fmt.Sprintf("⚠️ %v", res.Err)
		stager.stage.Commit()
		return
	}

	if err := stager.engine.LoadDirectory(res.DirName, res.Files); err != nil {
		repo.StatusBanner = fmt.Sprintf("⚠️ Failed loading %s/: %v", res.DirName, err)
		stager.stage.Commit()
		return
	}

	stager.syncDomainFromEngineLocked(fmt.Sprintf("%s directory '%s/' (%d files scanned).", verb, res.DirName, len(res.Files)))
	// Auto-select first changed file on load if repository is dirty
	if repo.RepoState == RepoStateReady && repo.SelectionKind == SelectionOverview {
		if len(repo.UnstagedFiles) > 0 {
			repo.SelectionKind = SelectionFile
			repo.SelectedKey = fileSelectionKey(FileAreaUnstaged, repo.UnstagedFiles[0].FilePath)
		} else if len(repo.StagedFiles) > 0 {
			repo.SelectionKind = SelectionFile
			repo.SelectedKey = fileSelectionKey(FileAreaStaged, repo.StagedFiles[0].FilePath)
		}
	}
	stager.stage.Commit()
}

func (stager *Stager) applyEngineDeltaAndRefresh(delta gitengine.DiskDelta, successBanner string, onBeforeSync func(*Repository)) {
	stager.applyEngineDeltaAndRefreshWithAfterHook(delta, successBanner, onBeforeSync, nil)
}

func (stager *Stager) applyEngineDeltaAndRefreshWithAfterHook(
	delta gitengine.DiskDelta,
	successBanner string,
	onBeforeSync func(*Repository),
	onAfterUnlocked func(),
) {
	if stager.provider == nil {
		stager.mu.Lock()
		stager.engine.MarkDeltaSynced(delta)
		repo := stager.ensureRepositoryObjectLocked()
		if onBeforeSync != nil {
			onBeforeSync(repo)
		}
		stager.syncDomainFromEngineLocked(successBanner)
		stager.stage.Commit()
		stager.mu.Unlock()
		if onAfterUnlocked != nil {
			onAfterUnlocked()
		}
		return
	}

	stager.provider.ApplyDelta(delta, func(err error) {
		if err != nil {
			// The in-memory repository is now ahead of the disk. Re-read the directory so
			// the UI reflects what is really on disk instead of a phantom state.
			stager.resyncFromDiskAfterError(friendlySyncError(err))
			return
		}

		stager.mu.Lock()
		repo := stager.ensureRepositoryObjectLocked()
		stager.engine.MarkDeltaSynced(delta)
		if onBeforeSync != nil {
			onBeforeSync(repo)
		}
		stager.syncDomainFromEngineLocked(successBanner)
		stager.stage.Commit()
		stager.mu.Unlock()

		if onAfterUnlocked != nil {
			onAfterUnlocked()
		}
	})
}

func friendlySyncError(err error) string {
	if errors.Is(err, fsbridge.ErrBrowserGitWriteBlocked) {
		return fmt.Sprintf("⚠️ Disk sync refused by the browser: %v. "+
			"Chrome does not allow web pages to create a `.git` folder or to write `.git/config` / `.git/hooks`.", err)
	}
	return fmt.Sprintf("⚠️ Disk sync error: %v", err)
}

// resyncFromDiskAfterError reloads the directory from disk (discarding unsynced in-memory
// changes) and shows the given banner. Must be called WITHOUT holding stager.mu.
func (stager *Stager) resyncFromDiskAfterError(banner string) {
	showBanner := func() {
		stager.mu.Lock()
		defer stager.mu.Unlock()
		stager.syncDomainFromEngineLocked(banner)
		stager.ensureRepositoryObjectLocked().StatusBanner = banner
		stager.stage.Commit()
	}
	if stager.provider == nil {
		showBanner()
		return
	}
	stager.provider.RefreshDirectory(func(res fsbridge.DirectoryReadResult) {
		if res.Err == nil && !res.Aborted {
			stager.mu.Lock()
			_ = stager.engine.LoadDirectory(res.DirName, res.Files)
			stager.mu.Unlock()
		}
		showBanner()
	})
}

func (stager *Stager) handleInitRepo(branchName string) {
	if strings.TrimSpace(branchName) == "" {
		branchName = "main"
	}
	delta, err := stager.engine.InitRepo(branchName)
	if err != nil {
		stager.mu.Lock()
		repo := stager.ensureRepositoryObjectLocked()
		repo.StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}

	banner := fmt.Sprintf("✅ Initialized Git repository on branch '%s' (%d .git files written).", branchName, len(delta.Writes))
	stager.applyEngineDeltaAndRefresh(delta, banner, nil)
}

func (stager *Stager) handlePrepareGitFolder(branchName string) {
	if strings.TrimSpace(branchName) == "" {
		branchName = "main"
	}
	delta, err := stager.engine.PrepareStagingGitDir(branchName)
	if err != nil {
		stager.mu.Lock()
		repo := stager.ensureRepositoryObjectLocked()
		repo.StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}

	banner := fmt.Sprintf(
		"✅ Created '%s/' folder on branch '%s'. Rename '%s' to '.git' in your file manager, then click Refresh.",
		gitengine.StagingGitDirName, branchName, gitengine.StagingGitDirName,
	)
	stager.applyEngineDeltaAndRefresh(delta, banner, nil)
}

func (stager *Stager) handleStageFile(relPath string) {
	delta, err := stager.engine.StageFile(relPath)
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}
	stager.applyEngineDeltaAndRefresh(delta, fmt.Sprintf("Staged %s", relPath), nil)
}

func (stager *Stager) handleUnstageFile(relPath string) {
	delta, err := stager.engine.UnstageFile(relPath)
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}
	stager.applyEngineDeltaAndRefresh(delta, fmt.Sprintf("Unstaged %s", relPath), nil)
}

func (stager *Stager) handleStageAll() {
	delta, err := stager.engine.StageAll()
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}
	stager.applyEngineDeltaAndRefresh(delta, "Staged all working-tree changes.", nil)
}

func (stager *Stager) handleUnstageAll() {
	delta, err := stager.engine.UnstageAll()
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}
	stager.applyEngineDeltaAndRefresh(delta, "Unstaged all files.", nil)
}

func (stager *Stager) handleDiscardFile(relPath string) {
	delta, err := stager.engine.DiscardFileChanges(relPath)
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}
	var afterDiscard func()
	if stager.isEmbedded && stager.embeddedCfg.OnWorktreeDiscard != nil {
		afterDiscard = func() {
			stager.embeddedCfg.OnWorktreeDiscard(stager.engine.RootGoDirectoryFiles())
		}
	}
	stager.applyEngineDeltaAndRefreshWithAfterHook(
		delta,
		fmt.Sprintf("Discarded working-tree changes in %s.", relPath),
		nil,
		afterDiscard,
	)
}

func (stager *Stager) handleSyncHostClick() {
	if !stager.isEmbedded || stager.embeddedCfg.OnSyncHostToDisk == nil || stager.provider == nil {
		return
	}
	files, err := stager.embeddedCfg.OnSyncHostToDisk()
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ Failed syncing DSM changes: %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}
	delta := gitengine.DiskDelta{
		Writes: files,
	}
	stager.provider.ApplyDelta(delta, func(errApply error) {
		if errApply != nil {
			stager.resyncFromDiskAfterError(friendlySyncError(errApply))
			return
		}
		stager.provider.RefreshDirectory(func(res fsbridge.DirectoryReadResult) {
			stager.handleDirectoryLoaded(res, "Synced model changes to")
		})
	})
}

func (stager *Stager) handleAutoCommit() {
	stager.mu.Lock()
	repo := stager.ensureRepositoryObjectLocked()
	authorName := strings.TrimSpace(repo.AuthorName)
	authorEmail := strings.TrimSpace(repo.AuthorEmail)
	autoStageAll := repo.AutoStageAll
	stager.mu.Unlock()

	if authorName == "" {
		authorName = "Browser User"
	}
	if authorEmail == "" {
		authorEmail = "user@browser.local"
	}

	commitMsg, err := stager.engine.GenerateCommitMessage(autoStageAll)
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ Auto-commit aborted: %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}

	stager.handleCommit(authorName, authorEmail, commitMsg, autoStageAll)
}

func (stager *Stager) handleCommit(authorName, authorEmail, commitMsg string, autoStageAll bool) {
	authorName = strings.TrimSpace(authorName)
	authorEmail = strings.TrimSpace(authorEmail)
	commitMsg = strings.TrimSpace(commitMsg)

	stager.mu.Lock()
	repo := stager.ensureRepositoryObjectLocked()
	repo.AuthorName = authorName
	repo.AuthorEmail = authorEmail
	repo.CommitMessage = commitMsg
	repo.AutoStageAll = autoStageAll
	stager.mu.Unlock()

	if stager.provider != nil {
		stager.provider.SaveAuthorPrefs(authorName, authorEmail)
	}

	hash, delta, err := stager.engine.Commit(authorName, authorEmail, commitMsg, autoStageAll)
	if err != nil {
		stager.mu.Lock()
		stager.ensureRepositoryObjectLocked().StatusBanner = fmt.Sprintf("⚠️ Commit aborted: %v", err)
		stager.stage.Commit()
		stager.mu.Unlock()
		return
	}

	fullHash := hash.String()
	shortHash := fullHash
	if len(shortHash) > 7 {
		shortHash = shortHash[:7]
	}
	subject := commitMsg
	if nl := strings.IndexByte(subject, '\n'); nl >= 0 {
		subject = strings.TrimSpace(subject[:nl])
	}
	banner := fmt.Sprintf("✅ Created commit %s — %s (%d .git files synced to disk).", shortHash, subject, len(delta.Writes))
	stager.applyEngineDeltaAndRefresh(delta, banner, func(r *Repository) {
		r.CommitMessage = ""
		r.SelectionKind = SelectionCommit
		r.SelectedKey = fullHash
	})
}

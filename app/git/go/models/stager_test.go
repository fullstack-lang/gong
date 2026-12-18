package models

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/app/git/go/fsbridge"
	"github.com/fullstack-lang/gong/app/git/go/gitengine"
	button "github.com/fullstack-lang/gong/lib/button/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	gogit "github.com/go-git/go-git/v5"
)

func findButtonByName(btnStage *button.Stage, name string) *button.Button {
	for _, b := range btnStage.GetInstancesSorted[*button.Button]() {
		if b.Name == name {
			return b
		}
	}
	return nil
}

func currentMarkdownText(mdStage *markdown.Stage) string {
	contents := mdStage.GetInstancesSorted[*markdown.Content]()
	if len(contents) == 0 {
		return ""
	}
	return contents[0].Content
}

func TestStagerEndToEndGitWorkflowOnTempDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module demo_data\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "stage_project.go"), []byte("package data\n\n// initialTask <Task>\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	stage := NewStage("git")
	provider := fsbridge.NewDefaultProvider(tmpDir)
	stager := NewStagerWithProvider(mux, stage, nil, provider)

	// 1. Click 'open-folder' -> directory has no .git yet, so UI must propose initialization
	openBtn := findButtonByName(stager.buttonStage, "open-folder")
	if openBtn == nil {
		t.Fatalf("expected open-folder button")
	}
	openBtn.OnClick()

	repo := stager.GetRepository()
	if repo.RepoState != RepoStateUninitialized {
		t.Fatalf("RepoState = %q, want %q", repo.RepoState, RepoStateUninitialized)
	}
	md := currentMarkdownText(stager.markdownStage)
	if !strings.Contains(md, "Not a Git Repository") || !strings.Contains(md, "Propose Initialization") {
		t.Errorf("expected uninitialized onboarding prompt in markdown, got:\n%s", md)
	}

	// 2. Click 'init-git-repo' button -> .git/ is created on disk and 2 untracked files appear
	initBtn := findButtonByName(stager.buttonStage, "init-git-repo")
	if initBtn == nil {
		t.Fatalf("expected init-git-repo button when directory is uninitialized")
	}
	initBtn.OnClick()

	if repo.RepoState != RepoStateReady {
		t.Fatalf("RepoState after init = %q, want %q", repo.RepoState, RepoStateReady)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, ".git", "HEAD")); err != nil {
		t.Fatalf("expected .git/HEAD written on disk: %v", err)
	}
	if len(repo.UnstagedFiles) != 2 {
		t.Fatalf("expected 2 unstaged files after init, got %d", len(repo.UnstagedFiles))
	}

	// Verify HTML escaping of '<Task>' inside colored unified diff markdown
	md = currentMarkdownText(stager.markdownStage)
	if strings.Contains(md, "<Task>") {
		t.Errorf("expected '<Task>' to be HTML-escaped in diff block, got raw '<Task>'")
	}

	// 3. Stage one file via its tree.Node checkbox
	var stageProjectNode *tree.Node
	for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
		if n.HasCheckboxButton && !n.IsChecked && strings.HasPrefix(n.Name, "stage_project.go") {
			stageProjectNode = n
			break
		}
	}
	if stageProjectNode == nil {
		t.Fatalf("expected tree checkbox node for unstaged stage_project.go")
	}
	stageProjectNode.OnIsCheckedChanged(true)

	if len(repo.StagedFiles) != 1 || repo.StagedFiles[0].FilePath != "stage_project.go" {
		t.Fatalf("expected stage_project.go in StagedFiles, got %+v", repo.StagedFiles)
	}
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "go.mod" {
		t.Fatalf("expected go.mod remaining in UnstagedFiles, got %+v", repo.UnstagedFiles)
	}

	// 4. Commit ONLY staged file (autoStageAll = false) via the Commit FormGroup
	stager.handleCommit("Thomas", "thomas@example.com", "Commit stage_project.go first", false)

	if len(repo.Commits) != 1 || repo.Commits[0].Subject != "Commit stage_project.go first" {
		t.Fatalf("expected 1 commit in repo.Commits, got %+v", repo.Commits)
	}
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "go.mod" {
		t.Fatalf("expected go.mod still unstaged after partial commit, got %+v", repo.UnstagedFiles)
	}

	// 5. Simulate external DSM save modifying stage_project.go on disk, then click Refresh
	if err := os.WriteFile(filepath.Join(tmpDir, "stage_project.go"), []byte("package data\n\n// initialTask <Task>\n// secondTask\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	refreshBtn := findButtonByName(stager.buttonStage, "refresh-folder")
	if refreshBtn == nil || refreshBtn.IsDisabled {
		t.Fatalf("expected enabled refresh-folder button")
	}
	refreshBtn.OnClick()

	if len(repo.UnstagedFiles) != 2 {
		t.Fatalf("expected 2 unstaged files (go.mod + modified stage_project.go) after Refresh, got %d", len(repo.UnstagedFiles))
	}

	// Verify commit form is staged and commit remaining changes with autoStageAll = true
	formGroups := stager.formStage.GetInstancesSorted[*form.FormGroup]()
	if len(formGroups) != 1 || formGroups[0].Name != "commit-form" {
		t.Fatalf("expected commit-form in formStage, got %+v", formGroups)
	}
	stager.handleCommit("Thomas", "thomas@example.com", "Add go.mod and secondTask", true)

	if len(repo.Commits) != 2 {
		t.Fatalf("expected 2 commits, got %d", len(repo.Commits))
	}
	if len(repo.StagedFiles) != 0 || len(repo.UnstagedFiles) != 0 {
		t.Fatalf("expected clean repository after second commit")
	}

	// 6. Independently open tmpDir with standard go-git PlainOpen to verify on-disk .git validity
	diskRepo, err := gogit.PlainOpen(tmpDir)
	if err != nil {
		t.Fatalf("gogit.PlainOpen on synced disk directory failed: %v", err)
	}
	headRef, err := diskRepo.Head()
	if err != nil {
		t.Fatalf("diskRepo.Head() failed: %v", err)
	}
	if headRef.Name().Short() != "main" {
		t.Errorf("HEAD branch = %q, want main", headRef.Name().Short())
	}
	headCommit, err := diskRepo.CommitObject(headRef.Hash())
	if err != nil {
		t.Fatalf("diskRepo.CommitObject failed: %v", err)
	}
	if strings.TrimSpace(headCommit.Message) != "Add go.mod and secondTask" {
		t.Errorf("HEAD commit message = %q, want 'Add go.mod and secondTask'", headCommit.Message)
	}
}

// chromiumSimulatedProvider wraps nativeProvider to simulate Chromium's File System Access
// picker mode and its security blocklist (forbidding creation of `.git` and writes to `.git/config` or `.git/hooks/*`).
type chromiumSimulatedProvider struct {
	fsbridge.Provider
	rootDir string
}

func (p *chromiumSimulatedProvider) SupportsInteractivePicker() bool {
	return true
}

func (p *chromiumSimulatedProvider) ApplyDelta(delta gitengine.DiskDelta, onComplete func(error)) {
	dotGitExists := false
	if info, err := os.Stat(filepath.Join(p.rootDir, ".git")); err == nil && info.IsDir() {
		dotGitExists = true
	}
	checkPath := func(rel string) error {
		if (rel == ".git" || strings.HasPrefix(rel, ".git/")) && !dotGitExists {
			return fmt.Errorf("%w: creating .git is blocked", fsbridge.ErrBrowserGitWriteBlocked)
		}
		if rel == ".git/config" || strings.HasPrefix(rel, ".git/hooks/") {
			return fmt.Errorf("%w: writing %s is blocked", fsbridge.ErrBrowserGitWriteBlocked, rel)
		}
		return nil
	}
	for _, d := range delta.Dirs {
		if err := checkPath(d); err != nil {
			onComplete(err)
			return
		}
	}
	for w := range delta.Writes {
		if err := checkPath(w); err != nil {
			onComplete(err)
			return
		}
	}
	p.Provider.ApplyDelta(delta, onComplete)
}

func TestBrowserModePrepareGitFolderRenameAndCommit(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "stage.go"), []byte("package data\n\n// v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	stage := NewStage("git-wasm-sim")
	provider := &chromiumSimulatedProvider{
		Provider: fsbridge.NewDefaultProvider(tmpDir),
		rootDir:  tmpDir,
	}
	stager := NewStagerWithProvider(mux, stage, nil, provider)

	// 1. Open uninitialized folder in simulated browser mode
	openBtn := findButtonByName(stager.buttonStage, "open-folder")
	if openBtn == nil {
		t.Fatalf("expected open-folder button")
	}
	openBtn.OnClick()

	repo := stager.GetRepository()
	if repo.RepoState != RepoStateUninitialized {
		t.Fatalf("RepoState = %q, want %q", repo.RepoState, RepoStateUninitialized)
	}
	if findButtonByName(stager.buttonStage, "init-git-repo") != nil {
		t.Fatalf("did not expect direct init-git-repo button in browser picker mode")
	}
	prepBtn := findButtonByName(stager.buttonStage, "prepare-git-folder")
	if prepBtn == nil {
		t.Fatalf("expected prepare-git-folder button in browser picker mode")
	}

	// 2. Click "Create 'git' Folder" -> writes git/HEAD, git/config, git/objects/*, git/refs/* on disk
	prepBtn.OnClick()

	for _, rel := range []string{
		"git/HEAD",
		"git/config",
		"git/description",
		"git/objects/info",
		"git/objects/pack",
		"git/refs/heads",
		"git/refs/tags",
	} {
		if _, err := os.Stat(filepath.Join(tmpDir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("expected %s created on disk: %v", rel, err)
		}
	}
	md := currentMarkdownText(stager.markdownStage)
	if !strings.Contains(md, "Almost ready") {
		t.Errorf("expected post-creation rename guidance in markdown, got:\n%s", md)
	}

	// 3. User renames "git" -> ".git" in their file manager and clicks Refresh
	if err := os.Rename(filepath.Join(tmpDir, "git"), filepath.Join(tmpDir, ".git")); err != nil {
		t.Fatalf("os.Rename git -> .git failed: %v", err)
	}
	refreshBtn := findButtonByName(stager.buttonStage, "refresh-folder")
	if refreshBtn == nil {
		t.Fatalf("expected refresh-folder button")
	}
	refreshBtn.OnClick()

	if repo.RepoState != RepoStateReady {
		t.Fatalf("RepoState after rename + refresh = %q, want %q", repo.RepoState, RepoStateReady)
	}
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "stage.go" {
		t.Fatalf("expected 1 unstaged file (stage.go), got %+v", repo.UnstagedFiles)
	}

	// 4. Commit from simulated browser mode (verifies no blocked .git/config write occurs)
	stager.handleCommit("Thomas", "thomas@example.com", "Initial browser commit after rename", true)
	if len(repo.Commits) != 1 {
		t.Fatalf("expected 1 commit, got %d (banner=%q)", len(repo.Commits), repo.StatusBanner)
	}

	// 5. Verify standard go-git PlainOpen accepts the resulting repository on disk
	diskRepo, err := gogit.PlainOpen(tmpDir)
	if err != nil {
		t.Fatalf("gogit.PlainOpen failed: %v", err)
	}
	headRef, err := diskRepo.Head()
	if err != nil || headRef.Name().Short() != "main" {
		t.Fatalf("unexpected HEAD ref: %v (err=%v)", headRef, err)
	}

	// 6. If native `git` CLI is installed on the test runner, verify C Git accepts `.git/` with zero warnings/errors
	if _, errLook := exec.LookPath("git"); errLook == nil {
		cmd := exec.Command("git", "status", "--porcelain")
		cmd.Dir = tmpDir
		out, errCmd := cmd.CombinedOutput()
		if errCmd != nil {
			t.Fatalf("native `git status` rejected the renamed .git directory: %v\n%s", errCmd, string(out))
		}
		if strings.TrimSpace(string(out)) != "" {
			t.Fatalf("expected clean `git status --porcelain` after browser commit, got:\n%s", string(out))
		}
	}
}

func TestStagerOneClickAutoCommitWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	stageV1 := `// file generated by gong
package data

func Stage(stage *models.Stage) {
	__models__Task__00000000_ := (&models.Task{Name: ` + "`Design Architecture`" + `}).Stage(stage)
	_ = __models__Task__00000000_
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module auto_demo\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "stage_project.go"), []byte(stageV1), 0o644); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	stage := NewStage("git-auto-commit")
	provider := fsbridge.NewDefaultProvider(tmpDir)
	stager := NewStagerWithProvider(mux, stage, nil, provider)

	openBtn := findButtonByName(stager.buttonStage, "open-folder")
	if openBtn == nil {
		t.Fatalf("expected open-folder button")
	}
	openBtn.OnClick()

	initBtn := findButtonByName(stager.buttonStage, "init-git-repo")
	if initBtn == nil {
		t.Fatalf("expected init-git-repo button")
	}
	initBtn.OnClick()

	// 1. Auto Commit initial snapshot in one click
	autoBtn := findButtonByName(stager.buttonStage, "auto-commit")
	if autoBtn == nil || autoBtn.IsDisabled {
		t.Fatalf("expected enabled auto-commit button when files are dirty, got %+v", autoBtn)
	}
	if !strings.Contains(autoBtn.ToolTipText, "Initial commit (go.mod, stage_project.go)") {
		t.Errorf("expected live preview tooltip on auto-commit button, got %q", autoBtn.ToolTipText)
	}
	autoBtn.OnClick()

	repo := stager.GetRepository()
	if len(repo.Commits) != 1 || repo.Commits[0].Subject != "Initial commit (go.mod, stage_project.go)" {
		t.Fatalf("unexpected initial auto-commit: %+v", repo.Commits)
	}

	// Clean working tree -> auto-commit button must be disabled
	autoBtn = findButtonByName(stager.buttonStage, "auto-commit")
	if autoBtn == nil || !autoBtn.IsDisabled {
		t.Fatalf("expected auto-commit button disabled when working tree is clean")
	}

	// 2. External DSM edit adds Task "Release v2.5" -> Refresh -> One-click Auto Commit
	stageV2 := `// file generated by gong
package data

func Stage(stage *models.Stage) {
	__models__Task__00000000_ := (&models.Task{Name: ` + "`Design Architecture`" + `}).Stage(stage)
	__models__Task__00000001_ := (&models.Task{Name: ` + "`Release v2.5`" + `}).Stage(stage)
	_ = __models__Task__00000000_
	_ = __models__Task__00000001_
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "stage_project.go"), []byte(stageV2), 0o644); err != nil {
		t.Fatal(err)
	}
	findButtonByName(stager.buttonStage, "refresh-folder").OnClick()

	autoBtn = findButtonByName(stager.buttonStage, "auto-commit")
	if autoBtn == nil || autoBtn.IsDisabled {
		t.Fatalf("expected enabled auto-commit after refresh")
	}
	autoBtn.OnClick()

	if len(repo.Commits) != 2 || repo.Commits[0].Subject != `Update stage_project.go: add Task "Release v2.5"` {
		t.Fatalf("expected semantic DSM auto-commit subject, got %q", repo.Commits[0].Subject)
	}

	// 3. Respect live-toggled AutoStageAll = false (commit only staged file)
	if err := os.WriteFile(filepath.Join(tmpDir, "notes.md"), []byte("# Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "scratch.md"), []byte("untracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	findButtonByName(stager.buttonStage, "refresh-folder").OnClick()

	var autoStageCB *form.CheckBox
	for _, cb := range stager.formStage.GetInstancesSorted[*form.CheckBox]() {
		if cb.Name == "Stage all changes before commit" {
			autoStageCB = cb
			break
		}
	}
	if autoStageCB == nil || autoStageCB.Proxy == nil {
		t.Fatalf("expected live CheckBox for AutoStageAll")
	}
	autoStageCB.Value = false
	autoStageCB.Proxy.Updated()

	// Nothing staged yet and AutoStageAll is false -> auto-commit button must be disabled
	autoBtn = findButtonByName(stager.buttonStage, "auto-commit")
	if autoBtn == nil || !autoBtn.IsDisabled {
		t.Fatalf("expected auto-commit disabled when AutoStageAll=false and 0 staged files")
	}

	// Stage only notes.md -> auto-commit button re-enables and commits only notes.md
	stager.handleStageFile("notes.md")
	autoBtn = findButtonByName(stager.buttonStage, "auto-commit")
	if autoBtn == nil || autoBtn.IsDisabled {
		t.Fatalf("expected auto-commit enabled once notes.md is staged")
	}
	autoBtn.OnClick()

	if len(repo.Commits) != 3 || repo.Commits[0].Subject != "Add notes.md" {
		t.Fatalf("expected staged-only auto-commit 'Add notes.md', got %q", repo.Commits[0].Subject)
	}
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "scratch.md" {
		t.Fatalf("expected scratch.md to remain unstaged, got %+v", repo.UnstagedFiles)
	}
}

func findRecentFoldersRootNode(treeStage *tree.Stage) *tree.Node {
	trees := treeStage.GetInstancesSorted[*tree.Tree]()
	if len(trees) == 0 {
		return nil
	}
	for _, n := range trees[0].RootNodes {
		if strings.HasPrefix(n.Name, "Recent Folders (") {
			return n
		}
	}
	return nil
}

func TestStagerRecentDirectoriesMemoryAndTreeNavigation(t *testing.T) {
	base := t.TempDir()
	prefsFile := filepath.Join(base, "git_prefs.json")

	projectPaths := make([]string, 6)
	for i := 0; i < 6; i++ {
		dir := filepath.Join(base, fmt.Sprintf("proj_%d", i+1))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "stage.go"), []byte(fmt.Sprintf("package data // %d\n", i+1)), 0o644); err != nil {
			t.Fatal(err)
		}
		projectPaths[i] = dir
	}

	// Session 1: open 6 directories -> recent list remembers last 5
	provider1 := fsbridge.NewNativeProviderWithPrefsFile("", prefsFile)
	stager1 := NewStagerWithProvider(http.NewServeMux(), NewStage("git-recent-1"), nil, provider1)

	for _, p := range projectPaths {
		stager1.handleOpenNativePath(p)
	}

	recentRoot := findRecentFoldersRootNode(stager1.treeStage)
	if recentRoot == nil || len(recentRoot.Children) != fsbridge.MaxRecentDirectories {
		t.Fatalf("expected Recent Folders (5) node in tree, got %+v", recentRoot)
	}
	if recentRoot.Children[0].Name != "proj_6/ (current)" {
		t.Errorf("first recent node = %q, want 'proj_6/ (current)'", recentRoot.Children[0].Name)
	}

	// Session 2: restart Stager with fresh Stage & Provider reading persisted prefsFile
	provider2 := fsbridge.NewNativeProviderWithPrefsFile("", prefsFile)
	stager2 := NewStagerWithProvider(http.NewServeMux(), NewStage("git-recent-2"), nil, provider2)

	if stager2.GetRepository().RepoState != RepoStateNoDirectory {
		t.Fatalf("expected RepoStateNoDirectory on startup before user clicks a folder")
	}
	recentRoot2 := findRecentFoldersRootNode(stager2.treeStage)
	if recentRoot2 == nil || len(recentRoot2.Children) != 5 {
		t.Fatalf("expected 5 persisted recent folders on startup, got %+v", recentRoot2)
	}

	// Click proj_3/ in Recent Folders tree -> opens proj_3 in 1 click and promotes it to top
	var proj3Node *tree.Node
	for _, child := range recentRoot2.Children {
		if strings.HasPrefix(child.Name, "proj_3/") {
			proj3Node = child
			break
		}
	}
	if proj3Node == nil || proj3Node.OnClick == nil {
		t.Fatalf("expected clickable tree node for proj_3/")
	}
	proj3Node.OnClick(proj3Node)

	if stager2.GetRepository().Name != "proj_3" {
		t.Fatalf("opened repo Name = %q, want proj_3", stager2.GetRepository().Name)
	}
	recentRoot2 = findRecentFoldersRootNode(stager2.treeStage)
	if recentRoot2.Children[0].Name != "proj_3/ (current)" {
		t.Fatalf("expected proj_3 promoted to index 0, got %q", recentRoot2.Children[0].Name)
	}

	// Switch directly from proj_3 -> proj_5 in 1 click while proj_3 is open
	var proj5Node *tree.Node
	for _, child := range recentRoot2.Children {
		if strings.HasPrefix(child.Name, "proj_5/") {
			proj5Node = child
			break
		}
	}
	if proj5Node == nil {
		t.Fatalf("expected proj_5/ in recent folders")
	}
	proj5Node.OnClick(proj5Node)
	if stager2.GetRepository().Name != "proj_5" {
		t.Fatalf("switched repo Name = %q, want proj_5", stager2.GetRepository().Name)
	}

	// Forget one entry via its inline 'close' button
	recentRoot2 = findRecentFoldersRootNode(stager2.treeStage)
	lastChild := recentRoot2.Children[len(recentRoot2.Children)-1]
	if len(lastChild.Buttons) == 0 || lastChild.Buttons[0].OnClick == nil {
		t.Fatalf("expected forget button on recent folder node")
	}
	lastChild.Buttons[0].OnClick()

	recentRoot2 = findRecentFoldersRootNode(stager2.treeStage)
	if recentRoot2 == nil || len(recentRoot2.Children) != 4 {
		t.Fatalf("expected 4 recent folders after forget, got %+v", recentRoot2)
	}

	// Clear all via 'clear-recent-folders' button
	if len(recentRoot2.Buttons) == 0 || recentRoot2.Buttons[0].OnClick == nil {
		t.Fatalf("expected clear-recent-folders button on Recent Folders node")
	}
	recentRoot2.Buttons[0].OnClick()

	if findRecentFoldersRootNode(stager2.treeStage) != nil {
		t.Fatalf("expected Recent Folders node hidden once list is cleared")
	}
}

func TestEmbeddedStagerHostSyncBackAndDiscardCallbacks(t *testing.T) {
	tmpDir := t.TempDir()
	initialStageContent := "package data\n\n// initial task\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "stage_process.go"), []byte(initialStageContent), 0o644); err != nil {
		t.Fatal(err)
	}

	backClicked := false
	hostDirty := false
	var discardedSnapshot map[string][]byte

	provider := fsbridge.NewDefaultProvider(tmpDir)
	cfg := EmbeddedConfig{
		StackPrefix:       "process-git",
		HideDirectoryOpen: true,
		BackButtonLabel:   "Back",
		OnBackToHost: func() {
			backClicked = true
		},
		HasUnsyncedHost: func() bool {
			return hostDirty
		},
		OnSyncHostToDisk: func() (map[string][]byte, error) {
			hostDirty = false
			return map[string][]byte{
				"stage_process.go": []byte("package data\n\n// initial task\n// unsynced wasm task\n"),
			}, nil
		},
		OnWorktreeDiscard: func(worktreeGoFiles map[string][]byte) {
			discardedSnapshot = worktreeGoFiles
		},
	}

	stager := NewEmbeddedStagerWithProvider(http.NewServeMux(), NewStage("process-git"), provider, cfg)
	if stager.splitStage != nil {
		t.Fatalf("embedded Git stager must not allocate its own root splitStage")
	}
	if area := stager.BuildMainSplitArea(); area == nil || area.AsSplit == nil {
		t.Fatalf("expected non-nil BuildMainSplitArea()")
	}
	if findButtonByName(stager.buttonStage, "open-folder") != nil {
		t.Fatalf("expected open-folder button hidden when HideDirectoryOpen=true")
	}

	backBtn := findButtonByName(stager.buttonStage, "back-to-host")
	if backBtn == nil {
		t.Fatalf("expected back-to-host button in embedded toolbar")
	}
	backBtn.OnClick()
	if !backClicked {
		t.Fatalf("expected OnBackToHost callback invoked")
	}

	// Load directory, initialize Git repo, and commit baseline
	stager.SetAndLoadNativeDirectory(tmpDir)
	initBtn := findButtonByName(stager.buttonStage, "init-git-repo")
	if initBtn == nil {
		t.Fatalf("expected init-git-repo button")
	}
	initBtn.OnClick()
	findButtonByName(stager.buttonStage, "auto-commit").OnClick()

	// Simulate unsynced WASM DSM edit -> '* Sync Model' button and banner must appear
	hostDirty = true
	stager.RefreshViews()

	syncBtn := findButtonByName(stager.buttonStage, "sync-host-model")
	if syncBtn == nil {
		t.Fatalf("expected sync-host-model button when HasUnsyncedHost() is true")
	}
	if !strings.Contains(currentMarkdownText(stager.markdownStage), "Unsaved DSM model changes") {
		t.Errorf("expected unsaved DSM callout in markdown")
	}

	// Click '* Sync Model' -> writes files via provider and refreshes Git diff
	syncBtn.OnClick()
	repo := stager.GetRepository()
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "stage_process.go" {
		t.Fatalf("expected stage_process.go unstaged after syncing host model, got %+v", repo.UnstagedFiles)
	}
	if findButtonByName(stager.buttonStage, "sync-host-model") != nil {
		t.Fatalf("expected sync-host-model button hidden once hostDirty becomes false")
	}

	// Discard working-tree change via tree undo button -> OnWorktreeDiscard receives restored stage_process.go
	var discardBtn *tree.Button
	for _, n := range stager.treeStage.GetInstancesSorted[*tree.Node]() {
		for _, b := range n.Buttons {
			if b.Name == "discard-stage_process.go" {
				discardBtn = b
				break
			}
		}
	}
	if discardBtn == nil {
		t.Fatalf("expected discard button for stage_process.go")
	}
	discardBtn.OnClick()

	if discardedSnapshot == nil || string(discardedSnapshot["stage_process.go"]) != initialStageContent {
		t.Fatalf("expected OnWorktreeDiscard to receive restored stage_process.go, got %q", string(discardedSnapshot["stage_process.go"]))
	}
}

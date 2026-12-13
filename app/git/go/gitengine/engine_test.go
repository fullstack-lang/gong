package gitengine

import (
	"strings"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/cache"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/storage/filesystem"
)

func applyDeltaToMap(disk map[string][]byte, delta DiskDelta) {
	for k, v := range delta.Writes {
		cp := make([]byte, len(v))
		copy(cp, v)
		disk[k] = cp
	}
	for _, del := range delta.Deletes {
		delete(disk, del)
	}
}

func TestEngineFullLifecycleAndIncrementalSync(t *testing.T) {
	disk := map[string][]byte{
		"go.mod":           []byte("module my_model\n\ngo 1.24\n"),
		"stage_project.go": []byte("package data\n\nfunc Stage() {\n\t// task 1\n}\n"),
	}

	eng := NewEngine()
	if err := eng.LoadDirectory("my_model", disk); err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}

	// 1. Uninitialized state
	insp, err := eng.InspectState()
	if err != nil {
		t.Fatalf("InspectState failed: %v", err)
	}
	if insp.IsInitialized {
		t.Fatalf("expected IsInitialized = false before InitRepo")
	}
	if insp.TotalWorktreeFiles != 2 {
		t.Fatalf("TotalWorktreeFiles = %d, want 2", insp.TotalWorktreeFiles)
	}

	// 2. Initialize Git repo on 'main'
	initDelta, err := eng.InitRepo("main")
	if err != nil {
		t.Fatalf("InitRepo failed: %v", err)
	}
	if _, ok := initDelta.Writes[".git/HEAD"]; !ok {
		t.Fatalf("expected .git/HEAD in InitRepo DiskDelta, got writes: %v", initDelta.Writes)
	}
	if strings.Contains(string(initDelta.Writes[".git/config"]), "worktree =") {
		t.Errorf("unexpected core.worktree pollution in .git/config:\n%s", string(initDelta.Writes[".git/config"]))
	}
	applyDeltaToMap(disk, initDelta)
	eng.MarkDeltaSynced(initDelta)

	insp, err = eng.InspectState()
	if err != nil {
		t.Fatalf("InspectState after InitRepo failed: %v", err)
	}
	if !insp.IsInitialized || insp.BranchName != "main" {
		t.Fatalf("expected initialized repo on branch 'main', got init=%v branch=%q", insp.IsInitialized, insp.BranchName)
	}
	if len(insp.UnstagedFiles) != 2 {
		t.Fatalf("expected 2 untracked files in UnstagedFiles, got %d", len(insp.UnstagedFiles))
	}

	// 3. Stage & Unstage on unborn HEAD
	dStage, err := eng.StageFile("go.mod")
	if err != nil {
		t.Fatalf("StageFile on unborn HEAD failed: %v", err)
	}
	applyDeltaToMap(disk, dStage)
	eng.MarkDeltaSynced(dStage)

	insp, _ = eng.InspectState()
	if len(insp.StagedFiles) != 1 || insp.StagedFiles[0].Path != "go.mod" {
		t.Fatalf("expected go.mod staged, got %+v", insp.StagedFiles)
	}

	dUnstage, err := eng.UnstageFile("go.mod")
	if err != nil {
		t.Fatalf("UnstageFile on unborn HEAD failed: %v", err)
	}
	applyDeltaToMap(disk, dUnstage)
	eng.MarkDeltaSynced(dUnstage)

	insp, _ = eng.InspectState()
	if len(insp.StagedFiles) != 0 || len(insp.UnstagedFiles) != 2 {
		t.Fatalf("expected 0 staged and 2 unstaged after UnstageFile on unborn HEAD, got %d / %d", len(insp.StagedFiles), len(insp.UnstagedFiles))
	}

	// 4. Initial commit with autoStageAll=true
	hash1, dCommit1, err := eng.Commit("Alice", "alice@example.com", "Initial model snapshot", true)
	if err != nil {
		t.Fatalf("Commit 1 failed: %v", err)
	}
	if hash1.IsZero() {
		t.Fatalf("expected non-zero commit hash")
	}
	// Working tree files should not be rewritten on commit — only .git/** files
	for writtenPath := range dCommit1.Writes {
		if !strings.HasPrefix(writtenPath, ".git/") {
			t.Errorf("expected commit DiskDelta to only write .git/* files, got %q", writtenPath)
		}
	}
	applyDeltaToMap(disk, dCommit1)
	eng.MarkDeltaSynced(dCommit1)

	insp, _ = eng.InspectState()
	if len(insp.StagedFiles) != 0 || len(insp.UnstagedFiles) != 0 {
		t.Fatalf("expected clean tree after commit, got staged=%d unstaged=%d", len(insp.StagedFiles), len(insp.UnstagedFiles))
	}
	if len(insp.Commits) != 1 || insp.Commits[0].Subject != "Initial model snapshot" {
		t.Fatalf("expected 1 commit in log, got %+v", insp.Commits)
	}

	// 5. Simulate external edit + new untracked file, reload directory, inspect diff, discard untracked, commit modified
	disk["stage_project.go"] = []byte("package data\n\nfunc Stage() {\n\t// task 1\n\t// task 2 <Generic[*Task]>\n}\n")
	disk["scratch.txt"] = []byte("temporary\n")

	if err := eng.LoadDirectory("my_model", disk); err != nil {
		t.Fatalf("reload LoadDirectory failed: %v", err)
	}
	insp, _ = eng.InspectState()
	if len(insp.UnstagedFiles) != 2 {
		t.Fatalf("expected 2 unstaged changes after external edit, got %d", len(insp.UnstagedFiles))
	}

	// Discard untracked scratch.txt
	dDiscard, err := eng.DiscardFileChanges("scratch.txt")
	if err != nil {
		t.Fatalf("DiscardFileChanges failed: %v", err)
	}
	if len(dDiscard.Deletes) != 1 || dDiscard.Deletes[0] != "scratch.txt" {
		t.Fatalf("expected scratch.txt in DiskDelta.Deletes, got %+v", dDiscard.Deletes)
	}
	applyDeltaToMap(disk, dDiscard)
	eng.MarkDeltaSynced(dDiscard)

	insp, _ = eng.InspectState()
	if len(insp.UnstagedFiles) != 1 || insp.UnstagedFiles[0].Path != "stage_project.go" {
		t.Fatalf("expected only stage_project.go modified, got %+v", insp.UnstagedFiles)
	}
	if insp.UnstagedFiles[0].Additions != 1 || !strings.Contains(insp.UnstagedFiles[0].UnifiedDiff, "+	// task 2 <Generic[*Task]>") {
		t.Errorf("unexpected unified diff:\n%s", insp.UnstagedFiles[0].UnifiedDiff)
	}

	// Second commit
	_, dCommit2, err := eng.Commit("Alice", "alice@example.com", "Add task 2", true)
	if err != nil {
		t.Fatalf("Commit 2 failed: %v", err)
	}
	applyDeltaToMap(disk, dCommit2)
	eng.MarkDeltaSynced(dCommit2)

	// Re-open disk map in a brand-new Engine instance to prove persistence integrity
	eng2 := NewEngine()
	if err := eng2.LoadDirectory("my_model", disk); err != nil {
		t.Fatalf("eng2 LoadDirectory failed: %v", err)
	}
	insp2, err := eng2.InspectState()
	if err != nil {
		t.Fatalf("eng2 InspectState failed: %v", err)
	}
	if !insp2.IsInitialized || len(insp2.Commits) != 2 {
		t.Fatalf("expected 2 persisted commits in reloaded repo, got %+v", insp2.Commits)
	}
	if len(insp2.StagedFiles) != 0 || len(insp2.UnstagedFiles) != 0 {
		t.Fatalf("expected clean reloaded repo, got staged=%d unstaged=%d", len(insp2.StagedFiles), len(insp2.UnstagedFiles))
	}
}

func TestExecutableModePreservedOnBrowserReload(t *testing.T) {
	// Simulate an existing repo containing a 100755 executable script
	srcWT := memfs.New()
	srcGit, _ := srcWT.Chroot(".git")
	storer := filesystem.NewStorage(srcGit, cache.NewObjectLRUDefault())
	repo, err := git.Init(storer, srcWT)
	if err != nil {
		t.Fatalf("git.Init failed: %v", err)
	}
	if err := util.WriteFile(srcWT, "run.sh", []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	wt, _ := repo.Worktree()
	if _, err := wt.Add("run.sh"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	// Force index entry mode to Executable (0100755) as created by POSIX git
	idx, _ := storer.Index()
	ent, _ := idx.Entry("run.sh")
	ent.Mode = filemode.Executable
	_ = storer.SetIndex(idx)

	_, err = wt.Commit("Add executable script", &git.CommitOptions{})
	if err != nil {
		// Commit requires author in some versions if config is unset
		t.Logf("commit without author returned: %v", err)
	}

	// Collect raw byte map (losing OS FileMode metadata just like browser File API does)
	rawFiles := make(map[string][]byte)
	_ = collectBillyFiles(srcGit, "", ".git", rawFiles)
	_ = collectBillyFiles(srcWT, "", "", rawFiles)

	eng := NewEngine()
	if err := eng.LoadDirectory("script_repo", rawFiles); err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}
	insp, err := eng.InspectState()
	if err != nil {
		t.Fatalf("InspectState failed: %v", err)
	}
	if len(insp.UnstagedFiles) != 0 {
		t.Fatalf("expected 0 phantom mode-change diffs for executable file, got: %+v", insp.UnstagedFiles)
	}
}

func TestPrepareStagingGitDirAndCollisionProtection(t *testing.T) {
	disk := map[string][]byte{
		"stage.go": []byte("package data\n"),
	}

	eng := NewEngine()
	if err := eng.LoadDirectory("test-git2", disk); err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}

	delta, err := eng.PrepareStagingGitDir("main")
	if err != nil {
		t.Fatalf("PrepareStagingGitDir failed: %v", err)
	}
	for relPath := range delta.Writes {
		if !strings.HasPrefix(relPath, "git/") {
			t.Fatalf("expected all writes under 'git/', got %q", relPath)
		}
	}
	if _, ok := delta.Writes["git/HEAD"]; !ok {
		t.Fatalf("expected git/HEAD in writes")
	}
	if _, ok := delta.Writes["git/config"]; !ok {
		t.Fatalf("expected git/config in writes")
	}
	if len(delta.Dirs) < 4 {
		t.Fatalf("expected objects and refs subdirectories in delta.Dirs, got %v", delta.Dirs)
	}

	applyDeltaToMap(disk, delta)
	eng.MarkDeltaSynced(delta)

	insp, err := eng.InspectState()
	if err != nil {
		t.Fatalf("InspectState failed: %v", err)
	}
	if insp.IsInitialized || !insp.HasPreparedGitDir {
		t.Fatalf("expected IsInitialized=false, HasPreparedGitDir=true; got init=%v prepared=%v", insp.IsInitialized, insp.HasPreparedGitDir)
	}

	// Even if user clicks Refresh before renaming git -> .git, HasPreparedGitDir stays true and file count stays 1
	if err := eng.LoadDirectory("test-git2", disk); err != nil {
		t.Fatalf("LoadDirectory before rename failed: %v", err)
	}
	inspBeforeRename, err := eng.InspectState()
	if err != nil {
		t.Fatalf("InspectState before rename failed: %v", err)
	}
	if !inspBeforeRename.HasPreparedGitDir || inspBeforeRename.TotalWorktreeFiles != 1 {
		t.Fatalf("expected HasPreparedGitDir=true and TotalWorktreeFiles=1, got prepared=%v count=%d",
			inspBeforeRename.HasPreparedGitDir, inspBeforeRename.TotalWorktreeFiles)
	}

	// Simulate user renaming 'git/' -> '.git/' in their file manager
	for k, v := range disk {
		if strings.HasPrefix(k, "git/") {
			disk["."+k] = v
			delete(disk, k)
		}
	}
	if err := eng.LoadDirectory("test-git2", disk); err != nil {
		t.Fatalf("LoadDirectory after rename failed: %v", err)
	}
	inspReady, err := eng.InspectState()
	if err != nil {
		t.Fatalf("InspectState after rename failed: %v", err)
	}
	if !inspReady.IsInitialized || inspReady.HasPreparedGitDir || inspReady.BranchName != "main" {
		t.Fatalf("expected initialized repo on 'main', got init=%v prepared=%v branch=%q",
			inspReady.IsInitialized, inspReady.HasPreparedGitDir, inspReady.BranchName)
	}
	if len(inspReady.UnstagedFiles) != 1 || inspReady.UnstagedFiles[0].Path != "stage.go" {
		t.Fatalf("expected only stage.go in UnstagedFiles, got %+v", inspReady.UnstagedFiles)
	}

	// Verify collision protection when a directory already has a non-metadata 'git/' subfolder
	collidingDisk := map[string][]byte{
		"git/client.go": []byte("package git\n"),
	}
	engCollide := NewEngine()
	if err := engCollide.LoadDirectory("has-git-pkg", collidingDisk); err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}
	if _, err := engCollide.PrepareStagingGitDir("main"); err == nil {
		t.Fatalf("expected PrepareStagingGitDir to refuse overwriting existing git/client.go")
	}
}

package models

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/app/git/go/fsbridge"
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

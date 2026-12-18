package models

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	git_models "github.com/fullstack-lang/gong/app/git/go/models"
	button "github.com/fullstack-lang/gong/lib/button/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type testDirCommitHook struct {
	dirPath string
	stage   *Stage
}

func (h *testDirCommitHook) GetMarshallOnCommit() string {
	return h.dirPath
}

func (h *testDirCommitHook) BeforeCommit(stage *Stage) {
	if h.stage != nil && h.dirPath != "" {
		_ = h.stage.MarshallDirectory(h.dirPath)
	}
}

func findDsmButton(btnStage *button.Stage, name string) *button.Button {
	for _, b := range btnStage.GetInstancesSorted[*button.Button]() {
		if b.Name == name {
			return b
		}
	}
	return nil
}

func findSplitView(spStage *split.Stage, name string) *split.View {
	for _, v := range spStage.GetInstancesByOrder[*split.View]() {
		if v != nil && v.Name == name {
			return v
		}
	}
	return nil
}

func findGitDiscardButton(gitStager *git_models.Stager, btnName string) *tree.Button {
	if gitStager == nil || gitStager.GetTreeStage() == nil {
		return nil
	}
	for _, n := range gitStager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		for _, b := range n.Buttons {
			if b.Name == btnName {
				return b
			}
		}
	}
	return nil
}

func TestGitButtonAndViewVisibilityAcrossFileAndDirectoryLoads(t *testing.T) {
	mux := http.NewServeMux()
	stage := NewStage("project")
	probe := &stubProbe{formStage: form.NewStage("test-probe-form-vis")}
	stager := NewStager(mux, stage, probe, "")

	// 1. No directory loaded initially -> neither Git button nor Git view should appear
	if findDsmButton(stager.buttonStage, "Git") != nil {
		t.Fatalf("did not expect Git button when no directory is loaded")
	}
	if findSplitView(stager.splitStage, "Git") != nil {
		t.Fatalf("did not expect Git split.View when no directory is loaded")
	}

	// 2. Upload a directory via DirectoryToUpload -> both Git button and Git view must appear
	srcStage := NewStage("project")
	rootLib := (&Library{Name: "Lib", IsRootLibrary: true, IsExpanded: true}).Stage(srcStage)
	t1 := (&Task{Name: "Initial Task"}).Stage(srcStage)
	rootLib.RootTasks = append(rootLib.RootTasks, t1)
	dirFiles, err := srcStage.MarshallDirectoryFiles("demo_dir", nil)
	if err != nil {
		t.Fatalf("MarshallDirectoryFiles failed: %v", err)
	}

	dirUploads := stager.loadStage.GetInstancesSorted[*load.DirectoryToUpload]()
	if len(dirUploads) != 1 {
		t.Fatalf("expected 1 DirectoryToUpload")
	}
	dirUploads[0].OnAfterUpdate(stager.loadStage, dirUploads[0], &load.DirectoryToUpload{
		Name:         "demo_dir",
		EncodedFiles: load.EncodeDirectoryFiles(dirFiles),
	})

	if findDsmButton(stager.buttonStage, "Git") == nil {
		t.Fatalf("expected Git button to appear after loading a directory")
	}
	if findSplitView(stager.splitStage, "Git") == nil {
		t.Fatalf("expected Git split.View to appear after loading a directory")
	}

	// 3. Load a standalone .go file -> directory mode ends, so Git button and Git view disappear
	singleGo, err := srcStage.MarshallToString("", "main")
	if err != nil {
		t.Fatalf("MarshallToString failed: %v", err)
	}
	fileUploads := stager.loadStage.GetInstancesSorted[*load.FileToUpload]()
	fileUploads[0].OnAfterUpdate(stager.loadStage, fileUploads[0], &load.FileToUpload{
		Name:                 "standalone.go",
		Base64EncodedContent: base64.StdEncoding.EncodeToString([]byte(singleGo)),
	})

	if findDsmButton(stager.buttonStage, "Git") != nil {
		t.Fatalf("expected Git button removed after loading standalone .go file")
	}
	if findSplitView(stager.splitStage, "Git") != nil {
		t.Fatalf("expected Git split.View removed after loading standalone .go file")
	}
}

func TestNativeDirectoryGitWorkflowAndDiscardReload(t *testing.T) {
	tmpDir := t.TempDir()

	stage := NewStage("project")
	stage.SetSkipGoMod(true)
	rootLib := (&Library{Name: "MainLib", IsRootLibrary: true, IsExpanded: true}).Stage(stage)
	task1 := (&Task{Name: "Milestone 1"}).Stage(stage)
	rootLib.RootTasks = append(rootLib.RootTasks, task1)

	hook := &testDirCommitHook{dirPath: tmpDir, stage: stage}
	stage.OnInitCommitCallback = hook
	if err := stage.MarshallDirectory(tmpDir); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}

	mux := http.NewServeMux()
	probe := &stubProbe{formStage: form.NewStage("test-probe-form-git")}
	stager := NewStager(mux, stage, probe, tmpDir)

	// Git button & Git view must exist immediately when started on a directory
	gitBtn := findDsmButton(stager.buttonStage, "Git")
	if gitBtn == nil {
		t.Fatalf("expected Git button on startup with directory persistence")
	}
	gitView := findSplitView(stager.splitStage, "Git")
	if gitView == nil {
		t.Fatalf("expected Git split.View on startup with directory persistence")
	}

	// Click Git button -> selects Git view and loads directory into embedded Git stager
	gitBtn.OnClick()
	if !gitView.IsSelectedView {
		t.Fatalf("expected Git view selected after clicking Git button")
	}

	gitStager := stager.GetGitStager()
	if gitStager == nil {
		t.Fatalf("expected embedded Git stager initialized")
	}
	if gitStager.GetRepository().RepoState != git_models.RepoStateUninitialized {
		t.Fatalf("expected RepoStateUninitialized before git init, got %q", gitStager.GetRepository().RepoState)
	}

	// Initialize Git repository and Auto Commit initial DSM state right from the embedded Git view
	initBtn := findDsmButton(gitStager.GetButtonStage(), "init-git-repo")
	if initBtn == nil {
		t.Fatalf("expected init-git-repo button inside embedded Git view")
	}
	initBtn.OnClick()
	if _, err := os.Stat(filepath.Join(tmpDir, ".git", "HEAD")); err != nil {
		t.Fatalf("expected .git/HEAD on disk: %v", err)
	}

	autoCommitBtn := findDsmButton(gitStager.GetButtonStage(), "auto-commit")
	backBtn := findDsmButton(gitStager.GetButtonStage(), "back-to-host")
	if autoCommitBtn == nil || autoCommitBtn.IsDisabled {
		t.Fatalf("expected enabled auto-commit button")
	}
	autoCommitBtn.OnClick()
	if len(gitStager.GetRepository().Commits) != 1 {
		t.Fatalf("expected 1 Git commit after auto-commit")
	}

	// Switch back to DSM modeling view via Back button
	if backBtn == nil {
		t.Fatalf("expected back-to-host button")
	}
	backBtn.OnClick()
	if gitView.IsSelectedView {
		t.Fatalf("expected Git view deselected after clicking Back")
	}

	// Add a second Task in DSM and commit -> auto-marshals stage_project.go to tmpDir
	task2 := (&Task{Name: "Milestone 2"}).Stage(stage)
	stager.GetRootLibrary().RootTasks = append(stager.GetRootLibrary().RootTasks, task2)
	stage.Commit()

	// Select Git view via top-bar view OnClick -> refreshes and detects modified stage_project.go
	gitView = findSplitView(stager.splitStage, "Git")
	if gitView == nil || gitView.OnClick == nil {
		t.Fatalf("expected clickable Git view")
	}
	gitView.OnClick()

	repo := gitStager.GetRepository()
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "stage_project.go" {
		t.Fatalf("expected modified stage_project.go in UnstagedFiles, got %+v", repo.UnstagedFiles)
	}

	// Discard working-tree changes in Git -> restores stage_project.go AND reloads DSM stage back to 1 task!
	discardBtn := findGitDiscardButton(gitStager, "discard-stage_project.go")
	if discardBtn == nil {
		t.Fatalf("expected discard button for stage_project.go in embedded Git tree")
	}
	discardBtn.OnClick()

	tasksAfterDiscard := stage.GetInstancesSorted[*Task]()
	if len(tasksAfterDiscard) != 1 || tasksAfterDiscard[0].Name != "Milestone 1" {
		t.Fatalf("expected DSM stage reloaded back to 1 task ('Milestone 1') after Git discard, got %+v", tasksAfterDiscard)
	}
}

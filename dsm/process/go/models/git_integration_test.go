package models

import (
	"net/http"
	"strings"
	"testing"
	"time"

	git_models "github.com/fullstack-lang/gong/app/git/go/models"
	button "github.com/fullstack-lang/gong/lib/button/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	gogit "github.com/go-git/go-git/v5"
)

type processStubProbe struct {
	mux       *http.ServeMux
	formStage *form.Stage
}

func (s *processStubProbe) GetMux() *http.ServeMux                                           { return s.mux }
func (s *processStubProbe) Refresh()                                                         {}
func (s *processStubProbe) GetFormStage() *form.Stage                                        { return s.formStage }
func (s *processStubProbe) GetDataEditor() *split.AsSplit                                    { return nil }
func (s *processStubProbe) GetDiagramEditor() *split.AsSplitArea                             { return nil }
func (s *processStubProbe) FillUpFormFromGongstruct(instance any, name string)               {}
func (s *processStubProbe) AddNotification(date time.Time, message string)                   {}
func (s *processStubProbe) CommitNotificationTable()                                         {}
func (s *processStubProbe) ResetNotifications()                                              {}
func (s *processStubProbe) SetMaxElementsNbPerGongStructNode(nb int)                         {}
func (s *processStubProbe) GetMaxElementsNbPerGongStructNode() int                           { return 100 }
func (s *processStubProbe) AddCommitNavigationNode(appendChildrenNodeFunc func(GongNodeIF))  {}
func (s *processStubProbe) SetCommitMode(bool)                                               {}
func (s *processStubProbe) RefreshNavigationTree()                                           {}
func (s *processStubProbe) GetProbeLoadStageName() string                                    { return "process-probe-load" }
func (s *processStubProbe) UpdateSliceOfPointersCallback(inst any, fieldName string, sp any) {}
func (s *processStubProbe) SetUpdateSliceOfPointersCallback(cb func(any, string, any))       {}

type processDirCommitHook struct {
	dirPath string
	stage   *Stage
}

func (h *processDirCommitHook) GetMarshallOnCommit() string {
	return h.dirPath
}

func (h *processDirCommitHook) BeforeCommit(stage *Stage) {
	if h.stage != nil && h.dirPath != "" {
		_ = h.stage.MarshallDirectory(h.dirPath)
	}
}

func findProcessButton(btnStage *button.Stage, name string) *button.Button {
	if btnStage == nil {
		return nil
	}
	for _, b := range btnStage.GetInstancesSorted[*button.Button]() {
		if b.Name == name {
			return b
		}
	}
	return nil
}

func findProcessSplitView(spStage *split.Stage, name string) *split.View {
	if spStage == nil {
		return nil
	}
	for _, v := range spStage.GetInstancesByOrder[*split.View]() {
		if v != nil && v.Name == name {
			return v
		}
	}
	return nil
}

func TestProcessDsmGitButtonViewAndAutoCommitWorkflow(t *testing.T) {
	// 1. Without a directory loaded, dsm/process does not show a Git button or Git view
	emptyMux := http.NewServeMux()
	emptyStage := NewStage("process")
	emptyProbe := &processStubProbe{mux: emptyMux, formStage: form.NewStage("empty-process-form")}
	emptyStager := NewStager(emptyMux, emptyStage, emptyProbe)
	if findProcessButton(emptyStager.buttonStage, "Git") != nil {
		t.Fatalf("did not expect Git button in dsm/process when no directory is loaded")
	}
	if findProcessSplitView(emptyStager.splitStage, "Git") != nil {
		t.Fatalf("did not expect Git split.View in dsm/process when no directory is loaded")
	}

	// 2. Load a directory in dsm/process -> Git button and Git view appear and access full Git functions
	tmpDir := t.TempDir()
	stage := NewStage("process")
	stage.SetSkipGoMod(true)
	rootLib := (&Library{Name: "ProcessLib", IsRootLibrary: true, IsExpanded: true}).Stage(stage)
	proc1 := (&Process{Name: "Order Fulfillment"}).Stage(stage)
	rootLib.RootProcesses = append(rootLib.RootProcesses, proc1)

	hook := &processDirCommitHook{dirPath: tmpDir, stage: stage}
	stage.OnInitCommitCallback = hook
	if err := stage.MarshallDirectory(tmpDir); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}

	mux := http.NewServeMux()
	probe := &processStubProbe{mux: mux, formStage: form.NewStage("process-form")}
	stager := NewStager(mux, stage, probe)

	gitBtn := findProcessButton(stager.buttonStage, "Git")
	if gitBtn == nil {
		t.Fatalf("expected Git button in dsm/process when a directory is loaded")
	}
	gitView := findProcessSplitView(stager.splitStage, "Git")
	if gitView == nil {
		t.Fatalf("expected Git view tab in dsm/process when a directory is loaded")
	}

	// Click Git button -> opens Git view on tmpDir
	gitBtn.OnClick()
	if !gitView.IsSelectedView {
		t.Fatalf("expected Git view selected after clicking Git button")
	}

	gitStager := stager.GetGitStager()
	if gitStager == nil {
		t.Fatalf("expected embedded Git stager in dsm/process")
	}
	if gitStager.GetRepository().RepoState != git_models.RepoStateUninitialized {
		t.Fatalf("expected RepoStateUninitialized initially, got %q", gitStager.GetRepository().RepoState)
	}

	// Initialize Git repo & Auto Commit initial process model
	initBtn := findProcessButton(gitStager.GetButtonStage(), "init-git-repo")
	if initBtn == nil {
		t.Fatalf("expected init-git-repo button")
	}
	initBtn.OnClick()

	autoBtn := findProcessButton(gitStager.GetButtonStage(), "auto-commit")
	if autoBtn == nil || autoBtn.IsDisabled {
		t.Fatalf("expected enabled auto-commit button")
	}
	autoBtn.OnClick()

	// Return to Edit Process view, add a Task, and commit
	backBtn := findProcessButton(gitStager.GetButtonStage(), "back-to-host")
	if backBtn == nil {
		t.Fatalf("expected Back button in Git view")
	}
	backBtn.OnClick()

	editView := findProcessSplitView(stager.splitStage, "Edit Process")
	if editView == nil || !editView.IsSelectedView {
		t.Fatalf("expected return to 'Edit Process' view after clicking Back")
	}

	subProc := (&Process{Name: "Validate Payment"}).Stage(stage)
	proc1.SubProcesses = append(proc1.SubProcesses, subProc)
	stage.Commit()

	// Re-open Git view -> stage_process.go diff is detected and auto-committed cleanly
	gitBtn = findProcessButton(stager.buttonStage, "Git")
	gitBtn.OnClick()

	repo := gitStager.GetRepository()
	if len(repo.UnstagedFiles) != 1 || repo.UnstagedFiles[0].FilePath != "stage_process.go" {
		t.Fatalf("expected stage_process.go in UnstagedFiles, got %+v", repo.UnstagedFiles)
	}

	autoBtn = findProcessButton(gitStager.GetButtonStage(), "auto-commit")
	if autoBtn == nil || autoBtn.IsDisabled {
		t.Fatalf("expected enabled auto-commit button after process model edit")
	}
	autoBtn.OnClick()

	if len(repo.Commits) != 2 {
		t.Fatalf("expected 2 Git commits in dsm/process directory, got %d", len(repo.Commits))
	}

	// Verify standard go-git opens the resulting repository on disk
	diskRepo, err := gogit.PlainOpen(tmpDir)
	if err != nil {
		t.Fatalf("gogit.PlainOpen failed: %v", err)
	}
	headRef, err := diskRepo.Head()
	if err != nil {
		t.Fatalf("diskRepo.Head failed: %v", err)
	}
	headCommit, err := diskRepo.CommitObject(headRef.Hash())
	if err != nil {
		t.Fatalf("diskRepo.CommitObject failed: %v", err)
	}
	if !strings.Contains(headCommit.Message, "Validate Payment") {
		t.Errorf("expected semantic auto-commit message mentioning 'Validate Payment', got %q", headCommit.Message)
	}
}

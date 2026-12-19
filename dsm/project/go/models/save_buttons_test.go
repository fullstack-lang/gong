package models

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
)

type testFileCommitHook struct {
	filePath string
}

func (h *testFileCommitHook) GetMarshallOnCommit() string {
	return h.filePath
}

func (h *testFileCommitHook) BeforeCommit(stage *Stage) {}

func TestSaveAndSaveAsButtonsLifecycle(t *testing.T) {
	mux := http.NewServeMux()
	stage := NewStage("project")
	stage.MetaPackageImportPath = "github.com/fullstack-lang/gong/dsm/project/go/models"
	probe := &stubProbe{formStage: form.NewStage("test-probe-save-btns")}
	stager := NewStager(mux, stage, probe, "")

	// 1. Verify all 4 buttons are staged on startup
	goSave := findDsmButton(stager.buttonStage, "GoSave")
	goSaveAs := findDsmButton(stager.buttonStage, "GoSaveAs")
	goMulti := findDsmButton(stager.buttonStage, "GoMulti")
	goDir := findDsmButton(stager.buttonStage, "GoDir")
	if goSave == nil || goSaveAs == nil || goMulti == nil || goDir == nil {
		t.Fatalf("expected GoSave, GoSaveAs, GoMulti, and GoDir buttons; got save=%v saveAs=%v multi=%v dir=%v",
			goSave != nil, goSaveAs != nil, goMulti != nil, goDir != nil)
	}

	// 2. First click on GoSave with no active file prompts Save As with clean default name
	task1 := (&Task{Name: "Task Alpha"}).Stage(stage)
	stager.GetRootLibrary().RootTasks = append(stager.GetRootLibrary().RootTasks, task1)
	stage.Commit()

	goSave = findDsmButton(stager.buttonStage, "GoSave")
	if goSave.Label != "* Save" || goSave.MatButtonAppearance != button.MatButtonAppearanceFilled {
		t.Errorf("expected modified unbound GoSave to be filled '* Save', got label=%q appearance=%q",
			goSave.Label, goSave.MatButtonAppearance)
	}
	goSave.OnClick()

	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 {
		t.Fatalf("expected 1 FileToDownload after first GoSave, got %d", len(downloads))
	}
	saveAsRe := regexp.MustCompile(`^PROMPT_SAVE_AS_FILE_\d+_project-project\.go$`)
	if !saveAsRe.MatchString(downloads[0].Name) {
		t.Errorf("expected PROMPT_SAVE_AS_FILE_<token>_project-project.go, got %q", downloads[0].Name)
	}
	// Persistence label remains "no persistance" until browser confirms chosen filename
	if got := stager.GetPersistenceLabel(); got != "no persistance" {
		t.Errorf("expected persistence label 'no persistance' before confirmation, got %q", got)
	}

	// 3. Simulate browser confirming Save As to "my_schedule.go"
	uploads := stager.loadStage.GetInstancesSorted[*load.FileToUpload]()
	if len(uploads) != 1 {
		t.Fatalf("expected 1 FileToUpload staged")
	}
	uploads[0].OnAfterUpdate(stager.loadStage, uploads[0], &load.FileToUpload{
		Name: "__GONG_SAVED_FILE_NAME__:my_schedule.go",
	})

	if got := stager.GetPersistenceLabel(); got != "my_schedule.go" {
		t.Errorf("expected persistence label 'my_schedule.go', got %q", got)
	}
	goSave = findDsmButton(stager.buttonStage, "GoSave")
	if goSave.Label != "Save my_schedule.go" {
		t.Errorf("expected GoSave label 'Save my_schedule.go', got %q", goSave.Label)
	}

	// 4. Modify stage and click GoSave -> must save IN-PLACE to the same file "my_schedule.go"
	task2 := (&Task{Name: "Task Beta"}).Stage(stage)
	stager.GetRootLibrary().RootTasks = append(stager.GetRootLibrary().RootTasks, task2)
	stage.Commit()

	goSave = findDsmButton(stager.buttonStage, "GoSave")
	if goSave.Label != "* Save my_schedule.go" || goSave.MatButtonAppearance != button.MatButtonAppearanceFilled {
		t.Errorf("expected modified GoSave '* Save my_schedule.go' filled, got label=%q appearance=%q",
			goSave.Label, goSave.MatButtonAppearance)
	}
	goSave.OnClick()

	downloads = stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	if len(downloads) != 1 {
		t.Fatalf("expected 1 FileToDownload after in-place GoSave, got %d", len(downloads))
	}
	inPlaceRe := regexp.MustCompile(`^SAVE_FILE_IN_PLACE_\d+_my_schedule\.go$`)
	if !inPlaceRe.MatchString(downloads[0].Name) {
		t.Errorf("expected SAVE_FILE_IN_PLACE_<token>_my_schedule.go, got %q", downloads[0].Name)
	}
	decoded, err := base64.StdEncoding.DecodeString(downloads[0].Base64EncodedContent)
	if err != nil {
		t.Fatalf("DecodeString failed: %v", err)
	}
	if !strings.Contains(string(decoded), "Task Beta") {
		t.Errorf("expected serialized Go file to contain 'Task Beta'")
	}

	// 5. Click GoMulti (Timestamp .go) -> exports timestamped copy without hijacking active file name
	goMulti = findDsmButton(stager.buttonStage, "GoMulti")
	goMulti.OnClick()
	downloads = stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	tsRe := regexp.MustCompile(`^PROMPT_SAVE_FILE_DIALOG_\d{8} \d{4} my_schedule\.go$`)
	if len(downloads) != 1 || !tsRe.MatchString(downloads[0].Name) {
		t.Errorf("expected timestamped PROMPT_SAVE_FILE_DIALOG_ for my_schedule.go, got %v", downloads)
	}
	if got := stager.GetPersistenceLabel(); got != "my_schedule.go" {
		t.Errorf("expected active file still 'my_schedule.go' after timestamped export, got %q", got)
	}

	// 6. Click GoSaveAs -> prompts Save As suggesting "my_schedule.go" and switches active file on confirmation
	goSaveAs = findDsmButton(stager.buttonStage, "GoSaveAs")
	goSaveAs.OnClick()
	downloads = stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	saveAsExistingRe := regexp.MustCompile(`^PROMPT_SAVE_AS_FILE_\d+_my_schedule\.go$`)
	if len(downloads) != 1 || !saveAsExistingRe.MatchString(downloads[0].Name) {
		t.Errorf("expected PROMPT_SAVE_AS_FILE_<token>_my_schedule.go, got %v", downloads)
	}

	uploads = stager.loadStage.GetInstancesSorted[*load.FileToUpload]()
	uploads[0].OnAfterUpdate(stager.loadStage, uploads[0], &load.FileToUpload{
		Name: "__GONG_SAVED_FILE_NAME__:my_schedule_v2.go",
	})
	if got := stager.GetPersistenceLabel(); got != "my_schedule_v2.go" {
		t.Errorf("expected persistence label 'my_schedule_v2.go', got %q", got)
	}
}

func TestNativeFileSaveAndSaveAs(t *testing.T) {
	tmpDir := t.TempDir()
	nativePath := filepath.Join(tmpDir, "cli_project.go")

	stage := NewStage("project")
	rootLib := (&Library{Name: "MainLib", IsRootLibrary: true, IsExpanded: true}).Stage(stage)
	task1 := (&Task{Name: "Native Task"}).Stage(stage)
	rootLib.RootTasks = append(rootLib.RootTasks, task1)

	stage.OnInitCommitCallback = &testFileCommitHook{filePath: nativePath}

	mux := http.NewServeMux()
	probe := &stubProbe{formStage: form.NewStage("test-probe-native-save")}
	stager := NewStager(mux, stage, probe, nativePath)

	goSave := findDsmButton(stager.buttonStage, "GoSave")
	if goSave == nil || !strings.Contains(goSave.Label, "cli_project.go") {
		t.Fatalf("expected GoSave label to include 'cli_project.go', got %v", goSave)
	}

	goSave.OnClick()
	rawBytes, err := os.ReadFile(nativePath)
	if err != nil {
		t.Fatalf("expected GoSave to write %s directly on disk: %v", nativePath, err)
	}
	if !strings.Contains(string(rawBytes), "Native Task") {
		t.Errorf("expected written native file to contain 'Native Task'")
	}

	goSaveAs := findDsmButton(stager.buttonStage, "GoSaveAs")
	goSaveAs.OnClick()
	downloads := stager.loadStage.GetInstancesSorted[*load.FileToDownload]()
	saveAsNativeRe := regexp.MustCompile(`^PROMPT_SAVE_AS_FILE_\d+_cli_project\.go$`)
	if len(downloads) != 1 || !saveAsNativeRe.MatchString(downloads[0].Name) {
		t.Errorf("expected GoSaveAs to suggest cli_project.go via PROMPT_SAVE_AS_FILE_, got %v", downloads)
	}
}

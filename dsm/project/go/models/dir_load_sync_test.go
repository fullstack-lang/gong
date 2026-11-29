package models

import (
	"net/http"
	"strings"
	"testing"
	"time"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

type stubProbe struct {
	formStage *form.Stage
}

func (s *stubProbe) Refresh()                                                             {}
func (s *stubProbe) GetFormStage() *form.Stage                                            { return s.formStage }
func (s *stubProbe) GetDataEditor() *split.AsSplit                                        { return nil }
func (s *stubProbe) GetDiagramEditor() *split.AsSplitArea                                 { return nil }
func (s *stubProbe) FillUpFormFromGongstruct(instance any, name string)                   {}
func (s *stubProbe) AddNotification(date time.Time, message string)                       {}
func (s *stubProbe) CommitNotificationTable()                                             {}
func (s *stubProbe) ResetNotifications()                                                  {}
func (s *stubProbe) SetMaxElementsNbPerGongStructNode(nb int)                             {}
func (s *stubProbe) GetMaxElementsNbPerGongStructNode() int                               { return 100 }
func (s *stubProbe) AddCommitNavigationNode(appendChildrenNodeFunc func(GongNodeIF))      {}
func (s *stubProbe) SetCommitMode(bool)                                                   {}
func (s *stubProbe) RefreshNavigationTree()                                               {}
func (s *stubProbe) GetProbeLoadStageName() string                                        { return "probe-load" }
func (s *stubProbe) UpdateSliceOfPointersCallback(instance any, fieldName string, sp any) {}
func (s *stubProbe) SetUpdateSliceOfPointersCallback(cb func(any, string, any))           {}

func TestDirectoryLoadAndInPlaceSyncBridge(t *testing.T) {
	// 1. Build a populated stage and serialize it via MarshallDirectoryFiles (simulating WASM save)
	srcStage := NewStage("project")
	rootLib := (&Library{Name: "MainLib", IsRootLibrary: true, IsExpanded: true}).Stage(srcStage)
	task1 := (&Task{Name: "Design Bridge"}).Stage(srcStage)
	rootLib.RootTasks = append(rootLib.RootTasks, task1)

	if got := srcStage.GetDirStageFileName(); got != "stage_project.go" {
		t.Fatalf("GetDirStageFileName() = %q, want stage_project.go", got)
	}

	dirFiles, err := srcStage.MarshallDirectoryFiles("my_wasm_dir", nil)
	if err != nil {
		t.Fatalf("MarshallDirectoryFiles failed: %v", err)
	}
	if _, ok := dirFiles["go.mod"]; !ok {
		t.Fatalf("expected go.mod in MarshallDirectoryFiles output")
	}
	if !strings.Contains(string(dirFiles["go.mod"]), "module my_wasm_dir") {
		t.Errorf("unexpected go.mod:\n%s", string(dirFiles["go.mod"]))
	}
	if !strings.Contains(string(dirFiles["stage_project.go"]), "func StageProject(") {
		t.Errorf("unexpected stage_project.go:\n%s", string(dirFiles["stage_project.go"]))
	}

	// Simulate sibling DSM file in the same directory to verify coexistence
	dirFiles["stage_structure.go"] = []byte("package data\n")
	encodedPayload := load.EncodeDirectoryFiles(dirFiles)

	// 2. Boot a DSM Stager and simulate uploading the directory through DirectoryToUpload
	mux := http.NewServeMux()
	dstStage := NewStage("project")
	probe := &stubProbe{formStage: form.NewStage("test-probe-form")}
	stager := NewStager(mux, dstStage, probe, "")

	// Verify both FileToUpload and DirectoryToUpload are staged in loadStage
	if len(*stager.loadStage.GetInstancesSet[*load.FileToUpload]()) != 1 {
		t.Fatalf("expected 1 FileToUpload staged in loadStage")
	}
	dirUploads := stager.loadStage.GetInstancesSorted[*load.DirectoryToUpload]()
	if len(dirUploads) != 1 {
		t.Fatalf("expected 1 DirectoryToUpload staged in loadStage, got %d", len(dirUploads))
	}

	frontUpload := &load.DirectoryToUpload{
		Name:         "my_wasm_dir",
		EncodedFiles: encodedPayload,
	}
	dirUploads[0].OnAfterUpdate(stager.loadStage, dirUploads[0], frontUpload)

	// Verify Task was loaded into dstStage
	tasks := dstStage.GetInstancesSorted[*Task]()
	if len(tasks) != 1 || tasks[0].Name != "Design Bridge" {
		t.Fatalf("expected loaded task 'Design Bridge', got %v", tasks)
	}

	// 3. Modify stage and click GoDir button to trigger DirectoryToSync
	newTask := (&Task{Name: "Sync Disk"}).Stage(dstStage)
	stager.GetRootLibrary().RootTasks = append(stager.GetRootLibrary().RootTasks, newTask)
	dstStage.Commit()

	var goDirBtn, goMultiBtn *button.Button
	for _, b := range stager.buttonStage.GetInstancesSorted[*button.Button]() {
		switch b.Name {
		case "GoDir":
			goDirBtn = b
		case "GoMulti":
			goMultiBtn = b
		}
	}
	if goDirBtn == nil || goMultiBtn == nil {
		t.Fatalf("expected both GoMulti and GoDir buttons in DSM buttonStage")
	}
	if !strings.Contains(goDirBtn.Label, "my_wasm_dir") {
		t.Errorf("expected GoDir label to reference connected dir 'my_wasm_dir', got %q", goDirBtn.Label)
	}

	goDirBtn.OnClick()

	syncItems := stager.loadStage.GetInstancesSorted[*load.DirectoryToSync]()
	if len(syncItems) != 1 {
		t.Fatalf("expected 1 DirectoryToSync staged after clicking GoDir, got %d", len(syncItems))
	}
	syncedFiles, err := load.DecodeDirectoryFiles(syncItems[0].EncodedFiles)
	if err != nil {
		t.Fatalf("DecodeDirectoryFiles on synced payload failed: %v", err)
	}
	if !strings.Contains(string(syncedFiles["stage_project.go"]), "Sync Disk") {
		t.Errorf("expected newly added task 'Sync Disk' in synced stage_project.go")
	}
	if _, ok := syncedFiles["go.mod"]; !ok {
		t.Errorf("expected go.mod in synced files")
	}

	// 4. Verify skipGoMod preservation when opening a directory that has stage_*.go without go.mod
	skipGoModInput := map[string][]byte{
		"stage_project.go": syncedFiles["stage_project.go"],
	}
	dirUploadsAfter := stager.loadStage.GetInstancesSorted[*load.DirectoryToUpload]()
	dirUploadsAfter[0].OnAfterUpdate(stager.loadStage, dirUploadsAfter[0], &load.DirectoryToUpload{
		Name:         "repo_subpkg",
		EncodedFiles: load.EncodeDirectoryFiles(skipGoModInput),
	})

	for _, b := range stager.buttonStage.GetInstancesSorted[*button.Button]() {
		if b.Name == "GoDir" {
			goDirBtn = b
		}
	}
	goDirBtn.OnClick()
	syncItems2 := stager.loadStage.GetInstancesSorted[*load.DirectoryToSync]()
	syncedFiles2, err := load.DecodeDirectoryFiles(syncItems2[0].EncodedFiles)
	if err != nil {
		t.Fatalf("DecodeDirectoryFiles failed: %v", err)
	}
	if _, hasGoMod := syncedFiles2["go.mod"]; hasGoMod {
		t.Errorf("expected go.mod to be skipped when directory had stage_*.go without go.mod")
	}
}

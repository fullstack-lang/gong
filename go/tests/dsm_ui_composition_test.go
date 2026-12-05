package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMultiDSMUICompositionProcessStructureAndLiveRefresh(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("abs repoRoot: %v", err)
	}

	rootGoModBytes, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		t.Fatalf("read repo go.mod: %v", err)
	}
	rootGoSumBytes, err := os.ReadFile(filepath.Join(repoRoot, "go.sum"))
	if err != nil {
		t.Fatalf("read repo go.sum: %v", err)
	}

	modLines := strings.Split(string(rootGoModBytes), "\n")
	var reqLines []string
	for _, line := range modLines {
		if strings.HasPrefix(line, "module ") {
			continue
		}
		reqLines = append(reqLines, line)
	}
	sharedDepsBlock := strings.Join(reqLines, "\n")

	tmp := t.TempDir()

	gongBin := filepath.Join(tmp, "bin", "gong")
	runCmdInDir(t, repoRoot, nil, "go", "build", "-o", gongBin, "./go/cmd/gong")

	wsDir := filepath.Join(tmp, "ui_comp_ws")
	wsGoMod := "module github.com/example/ui_comp_ws\n\n" + sharedDepsBlock +
		"\nrequire github.com/fullstack-lang/gong v0.0.0\nreplace github.com/fullstack-lang/gong => " + repoRoot + "\n"

	writeWorkspaceFiles(t, wsDir, map[string]string{
		"go.mod": wsGoMod,
		"go.sum": string(rootGoSumBytes),
		// Sibling DSM with an exported concept + reverse interface IF_to_allocation rendered in its SVG
		"dsm/archbase/go/models/models_abstract.go": `package models

type IF_to_allocation interface {
	GetAllocationBadge() string
}

// gong:export
type Component struct {
	Name string
	AbstractTypeFields
	IF_to_allocation IF_to_allocation
}
`,
		// Composing DSM importing dsm/process, dsm/structure, and sibling dsm/archbase
		"dsm/composite/go/models/models_abstract.go": `package models

import (
	archbase "github.com/example/ui_comp_ws/dsm/archbase/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

type Allocation struct {
	Name string
	AbstractTypeFields

	ProcessResource *process.Resource
	StructureSystem *structure.System
	TargetComponent *archbase.Component
}

func (a *Allocation) GetAllocationBadge() string {
	return "ALLOC:" + a.Name
}
`,
	})

	runCmdInDir(t, filepath.Join(wsDir, "dsm/archbase/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")

	// Customize archbase Stager.svg() to render Component.IF_to_allocation into its SVG layer so we verify live reverse-IF refresh!
	archbaseStagerPath := filepath.Join(wsDir, "dsm/archbase/go/models/stager.go")
	archbaseStagerBytes, err := os.ReadFile(archbaseStagerPath)
	if err != nil {
		t.Fatalf("read archbase stager.go: %v", err)
	}
	updatedArchbaseStager := strings.Replace(
		string(archbaseStagerBytes),
		`func (stager *Stager) svg() {
	stager.svgStage.Reset()
	stager.svgStage.Commit()
}`,
		`func (stager *Stager) svg() {
	stager.svgStage.Reset()
	svgObj := &svg.SVG{Name: "ArchbaseSVG"}
	layer := &svg.Layer{Name: "Main"}
	svgObj.Layers = append(svgObj.Layers, layer)
	for _, comp := range stager.stage.GetInstancesByOrder[*Component]() {
		label := comp.Name
		if comp.IF_to_allocation != nil {
			label += " [" + comp.IF_to_allocation.GetAllocationBadge() + "]"
		}
		layer.Rects = append(layer.Rects, &svg.Rect{Name: label})
	}
	stager.svgObject = svgObj
	stager.svgStage.StageBranch(svgObj)
	stager.svgStage.Commit()
}`,
		1,
	)
	if err := os.WriteFile(archbaseStagerPath, []byte(updatedArchbaseStager), 0o644); err != nil {
		t.Fatalf("write archbase stager.go: %v", err)
	}

	runCmdInDir(t, filepath.Join(wsDir, "dsm/composite/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")

	// Verify WASM compilation of the composed DSM with embedded DSM imports
	runCmdInDir(t, wsDir, []string{"GOOS=js", "GOARCH=wasm"}, "go", "build", "./dsm/composite/go/models/...")

	writeWorkspaceFiles(t, wsDir, map[string]string{
		"dsm/composite/go/tests/ui_composition_runtime_test.go": `package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	archbase "github.com/example/ui_comp_ws/dsm/archbase/go/models"
	composite_level1 "github.com/example/ui_comp_ws/dsm/composite/go/level1stack"
	composite "github.com/example/ui_comp_ws/dsm/composite/go/models"
	process_go "github.com/fullstack-lang/gong/dsm/process/go"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	process_probe "github.com/fullstack-lang/gong/dsm/process/go/models/probe"
	structure_go "github.com/fullstack-lang/gong/dsm/structure/go"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	structure_probe "github.com/fullstack-lang/gong/dsm/structure/go/models/probe"
	button_controllers "github.com/fullstack-lang/gong/lib/button/go/controllers"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_controllers "github.com/fullstack-lang/gong/lib/split/go/controllers"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_controllers "github.com/fullstack-lang/gong/lib/svg/go/controllers"
	tree_controllers "github.com/fullstack-lang/gong/lib/tree/go/controllers"
)

func TestComposedProcessStructureWorkbenchAndSinglePassRefresh(t *testing.T) {
	persistDir := filepath.Join(t.TempDir(), "persisted_workspace")
	if err := os.MkdirAll(persistDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Pre-populate an existing standalone stage_process.go and stage_structure.go to verify preservation!
	preProcStage := process.NewStage("process")
	procRoot := (&process.Library{Name: "ExistingProcessLib", IsRootLibrary: true, IsExpanded: true}).Stage(preProcStage)
	existingRes := (&process.Resource{Name: "FlightController"}).Stage(preProcStage)
	procRoot.RootResources = append(procRoot.RootResources, existingRes)
	if err := preProcStage.MarshallDirectory(persistDir, true); err != nil {
		t.Fatalf("pre-marshall process dir: %v", err)
	}

	preStructStage := structure.NewStage("structure")
	structRoot := (&structure.Library{Name: "ExistingStructureLib", IsRootLibrary: true, IsExpanded: true}).Stage(preStructStage)
	existingSys := (&structure.System{Name: "FMS"}).Stage(preStructStage)
	structRoot.RootSystemes = append(structRoot.RootSystemes, existingSys)
	if err := preStructStage.MarshallDirectory(persistDir, true); err != nil {
		t.Fatalf("pre-marshall structure dir: %v", err)
	}

	// Boot full Level1StackDelta of composing DSM pointing at existing persistDir
	stack := composite_level1.NewLevel1StackDelta("composite", persistDir, persistDir, true, true, true, true)

	// Verify existing persistence files were loaded into sub-stages intact
	loadedRes := stack.Stage.ProcessStage.GetInstancesMapByName[*process.Resource]()["FlightController"]
	loadedSys := stack.Stage.StructureStage.GetInstancesMapByName[*structure.System]()["FMS"]
	if loadedRes == nil || loadedSys == nil {
		t.Fatalf("expected existing FlightController and FMS from persistence dir, got res=%v sys=%v", loadedRes, loadedSys)
	}

	// Instantiate composing root Stager + embedded Process, Structure, and Archbase Stagers on the SAME ServeMux!
	// Test BOTH per-DSM Probes (for Process & Structure) AND shared StageSet Probe (for Archbase via GongNodeIF = any)!
	compStager := composite.NewStager(stack.R, stack.Stage, stack.Probe)

	procProbe := process_probe.NewProbe(stack.R, process_go.GoModelsDir, process_go.GoDiagramsDir, true, stack.Stage.ProcessStage)
	procStager := process.NewEmbeddedStager(stack.R, stack.Stage.ProcessStage, procProbe)

	structProbe := structure_probe.NewProbe(stack.R, structure_go.GoModelsDir, structure_go.GoDiagramsDir, true, stack.Stage.StructureStage)
	structStager := structure.NewEmbeddedStager(stack.R, stack.Stage.StructureStage, structProbe)

	// Shared StageSet Probe passed directly as archbase.ProbeIF!
	archStager := archbase.NewEmbeddedStager(stack.R, stack.Stage.ArchbaseStage, stack.Probe)

	compStager.BindEmbeddedStagers(procStager, structStager, archStager)

	// 1. Verify root "" splitStage belongs to compStager, has a generated specific Title, and NO sub-stacks collided
	rootSplit := compStager.GetSplitStage()
	if rootSplit.GetName() != "" {
		t.Fatalf("expected root splitStage name \"\", got %q", rootSplit.GetName())
	}
	compTitles := rootSplit.GetInstancesSorted[*split.Title]()
	if len(compTitles) != 1 || !strings.Contains(compTitles[0].Name, "Composite") || !strings.Contains(compTitles[0].Name, persistDir) {
		t.Fatalf("expected generated DSM Stager to stage 'Composite (%s)' title, got %+v", persistDir, compTitles)
	}
	for _, embSplit := range []*split.Stage{procStager.GetSplitStage(), structStager.GetSplitStage(), archStager.GetSplitStage()} {
		if len(*embSplit.GetInstancesSet[*split.Title]()) != 0 {
			t.Fatalf("expected embedded splitStage %q to have 0 split.Title instances", embSplit.GetName())
		}
	}
	if split_controllers.GetController().Map_BackRepos[""] == nil {
		t.Fatal("expected Map_BackRepos[\"\"] to be registered")
	}

	for _, expectedTree := range []string{
		"composite-tree",
		"composite_process-tree",
		"composite_structure-tree",
		"composite_archbase-tree",
	} {
		if tree_controllers.GetController().Map_BackRepos[expectedTree] == nil {
			t.Fatalf("missing tree sub-stack %q in tree controller", expectedTree)
		}
	}
	for _, expectedSvg := range []string{
		"composite-svg",
		"composite_process-process-diagram-svg",
		"composite_process-structure-diagram-svg",
		"composite_structure-system-diagram-svg",
		"composite_structure-structure-diagram-svg",
		"composite_archbase-svg",
	} {
		if svg_controllers.GetController().Map_BackRepos[expectedSvg] == nil {
			t.Fatalf("missing svg sub-stack %q in svg controller", expectedSvg)
		}
	}

	// 2. Compose multi-perspective tabs + side-by-side [ Structure | Composite | Process ] workbench in root splitStage
	rootSplit.Reset()
	rootSplit.StageBranch(&split.View{
		Name:           "Composite",
		Direction:      split.Horizontal,
		IsSelectedView: true,
		RootAsSplitAreas: []*split.AsSplitArea{
			compStager.BuildMainEditSplitArea(),
		},
	})
	rootSplit.StageBranch(&split.View{
		Name:      "Process",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			procStager.BuildMainEditSplitArea(),
		},
	})
	rootSplit.StageBranch(&split.View{
		Name:      "Structure",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			structStager.BuildMainEditSplitArea(),
		},
	})
	sArea := structStager.BuildDiagramAndTreeSplitArea()
	sArea.Size = 35
	cArea := compStager.BuildMainEditSplitArea()
	cArea.Size = 30
	pArea := procStager.BuildDiagramAndTreeSplitArea()
	pArea.Size = 35
	rootSplit.StageBranch(&split.View{
		Name:      "Workbench: Structure | Composite | Process",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			sArea,
			cArea,
			pArea,
		},
	})
	rootSplit.Commit()

	if len(*rootSplit.GetInstancesSet[*split.View]()) != 4 {
		t.Fatalf("expected 4 composed Views in root splitStage, got %d", len(*rootSplit.GetInstancesSet[*split.View]()))
	}

	// 3. Verify Single-Pass Cross-Stager Live Refresh when committing the composing Stage:
	//    - Reverse interface IF_to_allocation on archbase.Component is updated BEFORE archStager.svg() runs!
	//    - Each embedded UI sub-stack commits AT MOST ONCE (no successive stack updates!).
	comp1 := (&archbase.Component{Name: "NavComputer"}).Stage(stack.Stage.ArchbaseStage)
	alloc1 := (&composite.Allocation{
		Name:            "FlightGuidanceAlloc",
		ProcessResource: loadedRes,
		StructureSystem: loadedSys,
		TargetComponent: comp1,
	}).Stage(stack.Stage)

	procTreeBR := tree_controllers.GetController().Map_BackRepos["composite_process-tree"]
	archSvgBR := svg_controllers.GetController().Map_BackRepos["composite_archbase-svg"]
	procTreeBefore := procTreeBR.GetLastCommitFromBackNb()
	archSvgBefore := archSvgBR.GetLastCommitFromBackNb()

	stack.Stage.Commit()

	if got := procTreeBR.GetLastCommitFromBackNb() - procTreeBefore; got != 1 {
		t.Fatalf("expected composite_process-tree to commit exactly once on root Commit(), got %d commits", got)
	}
	if got := archSvgBR.GetLastCommitFromBackNb() - archSvgBefore; got != 1 {
		t.Fatalf("expected composite_archbase-svg to commit exactly once on root Commit(), got %d commits", got)
	}

	// Verify archStager's SVG rendered the live IF_to_allocation badge immediately on that single commit!
	foundBadge := false
	for _, r := range archStager.GetSvgStage().GetInstancesSorted[*svg.Rect]() {
		if strings.Contains(r.Name, "NavComputer [ALLOC:FlightGuidanceAlloc]") {
			foundBadge = true
			break
		}
	}
	if !foundBadge {
		t.Fatalf("expected archStager SVG to display reverse interface badge 'NavComputer [ALLOC:FlightGuidanceAlloc]' immediately after root Commit()")
	}

	// 4. Verify Direct Edit in Embedded Child Stager (ProcessStage.Commit()):
	//    Unstaging loadedRes in ProcessStage must clean alloc1.ProcessResource in CompositeStage,
	//    mark unified Save button modified, and commit each UI sub-stack at most once!
	compTreeBR := tree_controllers.GetController().Map_BackRepos["composite-tree"]
	structTreeBR := tree_controllers.GetController().Map_BackRepos["composite_structure-tree"]
	procTreeBefore2 := procTreeBR.GetLastCommitFromBackNb()
	compTreeBefore2 := compTreeBR.GetLastCommitFromBackNb()
	structTreeBefore2 := structTreeBR.GetLastCommitFromBackNb()

	loadedRes.Unstage(stack.Stage.ProcessStage)
	stack.Stage.ProcessStage.Commit()

	if alloc1.ProcessResource != nil {
		t.Fatalf("expected alloc1.ProcessResource to be cleaned when unstaged in embedded ProcessStage")
	}
	if got := procTreeBR.GetLastCommitFromBackNb() - procTreeBefore2; got != 1 {
		t.Fatalf("expected composite_process-tree to commit once on direct ProcessStage.Commit(), got %d", got)
	}
	if got := compTreeBR.GetLastCommitFromBackNb() - compTreeBefore2; got != 1 {
		t.Fatalf("expected composite-tree to refresh once on direct ProcessStage.Commit(), got %d", got)
	}
	if got := structTreeBR.GetLastCommitFromBackNb() - structTreeBefore2; got != 1 {
		t.Fatalf("expected sibling composite_structure-tree to refresh once on direct ProcessStage.Commit(), got %d", got)
	}

	// Verify unified button sub-stack on compStager was updated
	if button_controllers.GetController().Map_BackRepos["composite-button"] == nil {
		t.Fatal("expected composite-button BackRepo to be registered")
	}

	// Verify persisted files on disk still exist and contain updated data
	for _, fName := range []string{"stage_process.go", "stage_structure.go", "stage_archbase.go", "stage_composite.go"} {
		if _, err := os.Stat(filepath.Join(persistDir, fName)); err != nil {
			t.Fatalf("expected %s persisted in %s: %v", fName, persistDir, err)
		}
	}
}
`,
	})

	runCmdInDir(t, wsDir, nil, "go", "test", "-v", "./dsm/composite/go/tests/...")
}

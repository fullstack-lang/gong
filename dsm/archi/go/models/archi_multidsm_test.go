//go:build !js

package models_test

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/archi/go/level1stack"
	archi "github.com/fullstack-lang/gong/dsm/archi/go/models"
	process_embed "github.com/fullstack-lang/gong/dsm/process/go"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	process_probe "github.com/fullstack-lang/gong/dsm/process/go/models/probe"
	structure_embed "github.com/fullstack-lang/gong/dsm/structure/go"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	structure_probe "github.com/fullstack-lang/gong/dsm/structure/go/models/probe"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_controllers "github.com/fullstack-lang/gong/lib/svg/go/controllers"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_controllers "github.com/fullstack-lang/gong/lib/tree/go/controllers"
)

func svgContainsText(svgStage *svg.Stage, substr string) bool {
	for _, txt := range svgStage.GetInstancesSorted[*svg.RectAnchoredText]() {
		if strings.Contains(txt.Content, substr) {
			return true
		}
	}
	return false
}

func treeContainsText(treeStage *tree.Stage, substr string) bool {
	for _, n := range treeStage.GetInstancesSorted[*tree.Node]() {
		if strings.Contains(n.Name, substr) {
			return true
		}
	}
	return false
}

func TestPilotComposedDSM_ProcessStructure_FullLifecycle(t *testing.T) {
	// -------------------------------------------------------------------------
	// 1. Boot Composed Multi-DSM Stack + Unified Multi-View Stager
	// -------------------------------------------------------------------------
	persistDir := filepath.Join(t.TempDir(), "atcc_bundle")
	if err := os.MkdirAll(persistDir, 0o755); err != nil {
		t.Fatal(err)
	}

	stack := level1stack.NewLevel1StackDelta("archi", "", persistDir, true, true, true, false)
	archi.PopulateSampleATCCStage(stack.Stage)
	stager := archi.NewStager(stack.R, stack.Stage, stack.Probe)
	stack.Stage.Commit()

	// Verify all 5 composed Views exist on root splitStage ("") and follow the MMP two-tier banner architecture
	rootSplit := stager.GetSplitStage()
	if rootSplit.GetName() != "" {
		t.Fatalf("expected root splitStage name \"\", got %q", rootSplit.GetName())
	}
	if got := len(*rootSplit.GetInstancesSet[*split.View]()); got != 5 {
		t.Fatalf("expected 5 Views in unified splitStage, got %d", got)
	}

	var workbenchView, structureTopView, processTopView *split.View
	for _, v := range rootSplit.GetInstancesSorted[*split.View]() {
		switch v.Name {
		case "Workbench: Structure | Correspondence | Process":
			workbenchView = v
		case "Structure":
			structureTopView = v
		case "Process":
			processTopView = v
		}
	}
	if workbenchView == nil || len(workbenchView.RootAsSplitAreas) != 4 {
		t.Fatalf("expected 4 RootAsSplitAreas in Archi Workbench view, got %+v", workbenchView)
	}
	for i, check := range []struct {
		wantStack string
		wbStage   *split.Stage
		wantMain  string
	}{
		{stager.GetWbStructureSplitStage().GetName(), stager.GetWbStructureSplitStage(), "Edit Structure"},
		{stager.GetCorrSplitStage().GetName(), stager.GetCorrSplitStage(), "Pivot Correspondences"},
		{stager.GetWbProcessSplitStage().GetName(), stager.GetWbProcessSplitStage(), "Edit Process"},
	} {
		area := workbenchView.RootAsSplitAreas[i]
		if area.ShowNameInHeader {
			t.Fatalf("expected Workbench column %d ShowNameInHeader=false (banner rendered via split.Stage), got true", i)
		}
		if area.Split == nil || area.Split.StackName != check.wantStack {
			t.Fatalf("expected Workbench column %d to mount workbench split stack %q, got %+v", i, check.wantStack, area.Split)
		}
		wbViews := make(map[string]*split.View)
		for _, v := range check.wbStage.GetInstancesSorted[*split.View]() {
			wbViews[v.Name] = v
		}
		if mv := wbViews[check.wantMain]; mv == nil || !mv.ShowViewName || !mv.IsSelectedView {
			t.Fatalf("expected primary view %q with ShowViewName=true & IsSelectedView=true in %q, got %+v", check.wantMain, check.wantStack, mv)
		}
		for _, sec := range []string{"Tree Probe", "Svg Probe"} {
			if sv := wbViews[sec]; sv == nil || !sv.IsSecondaryView {
				t.Fatalf("expected secondary view %q in %q, got %+v", sec, check.wantStack, sv)
			}
		}
	}

	if structureTopView == nil || len(structureTopView.RootAsSplitAreas) != 1 || structureTopView.RootAsSplitAreas[0].Split == nil ||
		structureTopView.RootAsSplitAreas[0].Split.StackName != stager.GetStructureStager().GetSplitStage().GetName() {
		t.Fatalf("expected top-level 'Structure' view to mount Structure DSM splitStage, got %+v", structureTopView)
	}
	if processTopView == nil || len(processTopView.RootAsSplitAreas) != 1 || processTopView.RootAsSplitAreas[0].Split == nil ||
		processTopView.RootAsSplitAreas[0].Split.StackName != stager.GetProcessStager().GetSplitStage().GetName() {
		t.Fatalf("expected top-level 'Process' view to mount Process DSM splitStage, got %+v", processTopView)
	}

	unifiedProbeSplitName := stack.Probe.GetSplitStage().GetName()
	structureViews := make(map[string]*split.View)
	for _, v := range stager.GetStructureStager().GetSplitStage().GetInstancesSorted[*split.View]() {
		structureViews[v.Name] = v
	}
	for _, want := range []string{"Edit Structure", "Edit Structure with Probe", "Probe", "All", "Tree Probe", "Svg Probe", "ssg Probe"} {
		if structureViews[want] == nil {
			t.Fatalf("expected Structure splitStage to expose %q view, got %v", want, structureViews)
		}
	}
	if pv := structureViews["Probe"]; len(pv.RootAsSplitAreas) != 1 || pv.RootAsSplitAreas[0].Split == nil || pv.RootAsSplitAreas[0].Split.StackName != unifiedProbeSplitName {
		t.Fatalf("expected embedded Structure 'Probe' view to resolve unified probe split %q, got %+v", unifiedProbeSplitName, pv.RootAsSplitAreas)
	}

	processViews := make(map[string]*split.View)
	for _, v := range stager.GetProcessStager().GetSplitStage().GetInstancesSorted[*split.View]() {
		processViews[v.Name] = v
	}
	for _, want := range []string{"Edit Process", "Edit Process with Probe", "Probe", "All", "Tree Probe", "Svg Probe", "ssg Probe"} {
		if processViews[want] == nil {
			t.Fatalf("expected Process splitStage to expose %q view, got %v", want, processViews)
		}
	}
	if pv := processViews["Probe"]; len(pv.RootAsSplitAreas) != 1 || pv.RootAsSplitAreas[0].Split == nil || pv.RootAsSplitAreas[0].Split.StackName != unifiedProbeSplitName {
		t.Fatalf("expected embedded Process 'Probe' view to resolve unified probe split %q, got %+v", unifiedProbeSplitName, pv.RootAsSplitAreas)
	}

	// Verify zero sub-stack collisions across all 3 DSMs
	for _, expectedTree := range []string{
		"archi-tree",
		"archi_structure-tree",
		"archi_process-tree",
	} {
		if tree_controllers.GetController().Map_BackRepos[expectedTree] == nil {
			t.Fatalf("missing tree sub-stack %q", expectedTree)
		}
	}
	for _, expectedSvg := range []string{
		"archi-svg",
		"archi_structure-system-diagram-svg",
		"archi_process-process-diagram-svg",
	} {
		if svg_controllers.GetController().Map_BackRepos[expectedSvg] == nil {
			t.Fatalf("missing svg sub-stack %q", expectedSvg)
		}
	}

	// -------------------------------------------------------------------------
	// 2. Verify Reverse Interfaces on ALL 5 Pivot Concepts (System, Part, Resource, Participant, Data)
	// -------------------------------------------------------------------------
	sStage := stack.Stage.StructureStage
	pStage := stack.Stage.ProcessStage

	sysFDPS := sStage.GetInstancesMapByName[*structure.System]()["Flight Data Processing System"]
	partFDPS := sStage.GetInstancesMapByName[*structure.Part]()["FDPS Core"]
	sDataPlot := sStage.GetInstancesMapByName[*structure.Data]()["ASTERIX Cat048 Target Report"]
	resFDPS := pStage.GetInstancesMapByName[*process.Resource]()["Flight Data Server Cluster"]
	laneFlight := pStage.GetInstancesMapByName[*process.Participant]()["Flight Data Processing"]
	pDataPlot := pStage.GetInstancesMapByName[*process.Data]()["Radar Plot Stream"]

	if sysFDPS == nil || partFDPS == nil || sDataPlot == nil || resFDPS == nil || laneFlight == nil || pDataPlot == nil {
		t.Fatal("expected all sample pivot instances to exist in sub-stages")
	}
	if len(sysFDPS.IF_to_allocations) != 1 || sysFDPS.IF_to_allocations[0].GetName() != "Alloc_FlightDataChain" {
		t.Fatalf("unexpected sysFDPS.IF_to_allocations: %+v", sysFDPS.IF_to_allocations)
	}
	if len(partFDPS.IF_to_allocations) != 1 || !strings.Contains(partFDPS.IF_to_allocations[0].GetProcessCounterpartLabel(), "Flight Data Processing") {
		t.Fatalf("unexpected partFDPS.IF_to_allocations: %+v", partFDPS.IF_to_allocations)
	}
	if len(sDataPlot.IF_to_data_correspondences) != 1 || sDataPlot.IF_to_data_correspondences[0].GetProcessDataCounterpartLabel() != "PLOT" {
		t.Fatalf("unexpected sDataPlot.IF_to_data_correspondences: %+v", sDataPlot.IF_to_data_correspondences)
	}
	if len(resFDPS.IF_to_allocations) != 1 || !strings.Contains(resFDPS.IF_to_allocations[0].GetStructureCounterpartLabel(), "FDPS Core") {
		t.Fatalf("unexpected resFDPS.IF_to_allocations: %+v", resFDPS.IF_to_allocations)
	}
	if len(laneFlight.IF_to_allocations) != 2 {
		t.Fatalf("expected laneFlight to have 2 allocations (Alloc_FlightDataChain + Alloc_ATCC_Overall), got %d", len(laneFlight.IF_to_allocations))
	}
	if len(pDataPlot.IF_to_data_correspondences) != 1 || pDataPlot.IF_to_data_correspondences[0].GetStructureDataCounterpartLabel() != "CAT048" {
		t.Fatalf("unexpected pDataPlot.IF_to_data_correspondences: %+v", pDataPlot.IF_to_data_correspondences)
	}

	// Verify Composed SVG & Tree views:
	// - Library trees display ⇄ cross-DSM badges in composed mode
	// - Embedded Structure & Process SVG diagrams hide ⇄ badges by default (IsShowPivotCorrespondences == false)
	// - Toggling IsShowPivotCorrespondences shows and hides ⇄ badges on diagrams
	if !treeContainsText(stager.GetStructureStager().GetTreeStage(), "⇄") {
		t.Fatal("expected embedded Structure Tree to display ⇄ cross-DSM badges in composed mode")
	}
	if !treeContainsText(stager.GetProcessStager().GetTreeStage(), "⇄") {
		t.Fatal("expected embedded Process Tree to display ⇄ cross-DSM badges in composed mode")
	}
	if svgContainsText(stager.GetStructureStager().GetSvgStage(), "⇄") {
		t.Fatal("expected embedded Structure SVG diagram to hide ⇄ cross-DSM badges by default")
	}
	if svgContainsText(stager.GetProcessStager().GetSvgStage(), "⇄") {
		t.Fatal("expected embedded Process SVG diagram to hide ⇄ cross-DSM badges by default")
	}

	sDiag := sStage.GetInstancesMapByName[*structure.DiagramStructure]()["ATCC Context & Architecture"]
	pDiag := pStage.GetInstancesMapByName[*process.DiagramProcess]()["En-Route Control Process"]
	if sDiag == nil || pDiag == nil {
		t.Fatal("expected sample DiagramStructure and DiagramProcess")
	}
	sDiag.SetIsShowPivotCorrespondences(true)
	sStage.Commit()
	pDiag.SetIsShowPivotCorrespondences(true)
	pStage.Commit()

	if !svgContainsText(stager.GetStructureStager().GetSvgStage(), "⇄") {
		t.Fatal("expected embedded Structure SVG diagram to display ⇄ cross-DSM badges when IsShowPivotCorrespondences is true")
	}
	if !svgContainsText(stager.GetProcessStager().GetSvgStage(), "⇄") {
		t.Fatal("expected embedded Process SVG diagram to display ⇄ cross-DSM badges when IsShowPivotCorrespondences is true")
	}

	sDiag.SetIsShowPivotCorrespondences(false)
	sStage.Commit()
	pDiag.SetIsShowPivotCorrespondences(false)
	pStage.Commit()

	if svgContainsText(stager.GetStructureStager().GetSvgStage(), "⇄") {
		t.Fatal("expected embedded Structure SVG diagram to hide ⇄ cross-DSM badges after toggling off")
	}
	if svgContainsText(stager.GetProcessStager().GetSvgStage(), "⇄") {
		t.Fatal("expected embedded Process SVG diagram to hide ⇄ cross-DSM badges after toggling off")
	}

	if len(*stager.GetSvgStage().GetInstancesSet[*svg.Link]()) == 0 {
		t.Fatal("expected Correspondence SVG diagram to render orthogonal correspondence links")
	}

	// -------------------------------------------------------------------------
	// 3. Verify Directory Persistence (go.mod + E__ hooks + Order-Independent Stage<Model>())
	// -------------------------------------------------------------------------
	for _, fn := range []string{"go.mod", "stage_structure.go", "stage_process.go", "stage_archi.go"} {
		if _, err := os.Stat(filepath.Join(persistDir, fn)); err != nil {
			t.Fatalf("expected %s in persisted directory %s: %v", fn, persistDir, err)
		}
	}

	structBytes, _ := os.ReadFile(filepath.Join(persistDir, "stage_structure.go"))
	procBytes, _ := os.ReadFile(filepath.Join(persistDir, "stage_process.go"))
	corrBytes, _ := os.ReadFile(filepath.Join(persistDir, "stage_archi.go"))
	structSrc := string(structBytes)
	procSrc := string(procBytes)
	corrSrc := string(corrBytes)

	for _, mustHave := range []string{
		"var E__structure__System_",
		"var E__structure__Part_",
		"var E__structure__Data_",
		"func StageStructure(",
	} {
		if !strings.Contains(structSrc, mustHave) {
			t.Fatalf("missing %q in stage_structure.go", mustHave)
		}
	}
	if strings.Contains(structSrc, "E__structure__DiagramStructure") || strings.Contains(structSrc, "IF_to_") {
		t.Fatal("stage_structure.go must keep DiagramStructure stage-local and leave reverse IF_to_ untouched")
	}

	for _, mustHave := range []string{
		"var E__process__Resource_",
		"var E__process__Participant_",
		"var E__process__Data_",
		"func StageProcess(",
	} {
		if !strings.Contains(procSrc, mustHave) {
			t.Fatalf("missing %q in stage_process.go", mustHave)
		}
	}
	if strings.Contains(procSrc, "E__process__DiagramProcess") || strings.Contains(procSrc, "IF_to_") {
		t.Fatal("stage_process.go must keep DiagramProcess stage-local and leave reverse IF_to_ untouched")
	}

	for _, mustHave := range []string{
		"var E__archi__ResourceAllocation_",
		"var E__archi__DataCorrespondence_",
		"IF_to_allocations = append(",
		"IF_to_data_correspondences = append(",
		"func StageArchi(",
	} {
		if !strings.Contains(corrSrc, mustHave) {
			t.Fatalf("missing %q in stage_archi.go", mustHave)
		}
	}

	// Verify order-independent compiled Go Stage<Model>() execution in persistDir!
	orderTestSrc := `package data

import (
	"testing"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	archi "github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

func TestCompiledStageOrderIndependence(t *testing.T) {
	// Reverse order: StageArchi BEFORE StageStructure and StageProcess
	s := archi.NewStage("rev")
	StageArchi(s)
	StageProcess(s.ProcessStage)
	StageStructure(s.StructureStage)

	part := s.StructureStage.GetInstancesMapByName[*structure.Part]()["FDPS Core"]
	res := s.ProcessStage.GetInstancesMapByName[*process.Resource]()["Flight Data Server Cluster"]
	sData := s.StructureStage.GetInstancesMapByName[*structure.Data]()["ASTERIX Cat048 Target Report"]
	pData := s.ProcessStage.GetInstancesMapByName[*process.Data]()["Radar Plot Stream"]
	if part == nil || len(part.IF_to_allocations) == 0 {
		t.Fatalf("expected reverse IF on Part in reverse call order, got %+v", part)
	}
	if res == nil || len(res.IF_to_allocations) == 0 {
		t.Fatalf("expected reverse IF on Resource in reverse call order, got %+v", res)
	}
	if sData == nil || len(sData.IF_to_data_correspondences) == 0 || pData == nil || len(pData.IF_to_data_correspondences) == 0 {
		t.Fatalf("expected reverse IF on Data in reverse call order")
	}
}
`
	if err := os.WriteFile(filepath.Join(persistDir, "order_test.go"), []byte(orderTestSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	cmdOrder := exec.Command("go", "test", "-v", "./...")
	cmdOrder.Dir = persistDir
	if out, err := cmdOrder.CombinedOutput(); err != nil {
		t.Fatalf("go test in persisted module directory failed: %v\n%s", err, string(out))
	}
	_ = os.Remove(filepath.Join(persistDir, "order_test.go"))

	// -------------------------------------------------------------------------
	// 4. Verify Standalone Base DSM Mode: Empty Reverse Interface Endpoints + Nil Tombstone + Squash
	// -------------------------------------------------------------------------
	// 4a. Standalone Structure mode
	saStructStage := structure.NewStage("standalone_structure")
	if err := saStructStage.ParseAstDirectory(persistDir, true); err != nil {
		t.Fatalf("standalone Structure ParseAstDirectory failed: %v", err)
	}
	saMux1 := http.NewServeMux()
	saStructProbe := structure_probe.NewProbe(saMux1, structure_embed.GoModelsDir, structure_embed.GoDiagramsDir, true, saStructStage)
	saStructStager := structure.NewStager(saMux1, saStructStage, saStructProbe)

	for _, sys := range saStructStage.GetInstancesSorted[*structure.System]() {
		if len(sys.IF_to_allocations) != 0 {
			t.Fatalf("expected empty System.IF_to_allocations in standalone mode, got %+v", sys.IF_to_allocations)
		}
	}
	for _, pt := range saStructStage.GetInstancesSorted[*structure.Part]() {
		if len(pt.IF_to_allocations) != 0 {
			t.Fatalf("expected empty Part.IF_to_allocations in standalone mode, got %+v", pt.IF_to_allocations)
		}
	}
	for _, dt := range saStructStage.GetInstancesSorted[*structure.Data]() {
		if len(dt.IF_to_data_correspondences) != 0 {
			t.Fatalf("expected empty Data.IF_to_data_correspondences in standalone mode, got %+v", dt.IF_to_data_correspondences)
		}
	}
	if svgContainsText(saStructStager.GetSvgStage(), "⇄") || treeContainsText(saStructStager.GetTreeStage(), "⇄") {
		t.Fatal("expected ZERO ⇄ cross-DSM badges in standalone Structure SVG and Tree")
	}
	saPartFDPS := saStructStage.GetInstancesMapByName[*structure.Part]()["FDPS Core"]
	structure_probe.FillUpFormFromGongstruct(saPartFDPS, saStructProbe)
	for g := range saStructProbe.GetFormStage().FormGroups {
		for _, div := range g.FormDivs {
			if strings.HasPrefix(div.Name, "IF_to_") {
				t.Fatalf("expected standalone Structure Probe to omit empty reverse interface %q", div.Name)
			}
		}
	}

	// 4b. Standalone Process mode
	saProcStage := process.NewStage("standalone_process")
	if err := saProcStage.ParseAstDirectory(persistDir, true); err != nil {
		t.Fatalf("standalone Process ParseAstDirectory failed: %v", err)
	}
	saMux2 := http.NewServeMux()
	saProcProbe := process_probe.NewProbe(saMux2, process_embed.GoModelsDir, process_embed.GoDiagramsDir, true, saProcStage)
	saProcStager := process.NewStager(saMux2, saProcStage, saProcProbe)

	for _, res := range saProcStage.GetInstancesSorted[*process.Resource]() {
		if len(res.IF_to_allocations) != 0 {
			t.Fatalf("expected empty Resource.IF_to_allocations in standalone mode, got %+v", res.IF_to_allocations)
		}
	}
	for _, part := range saProcStage.GetInstancesSorted[*process.Participant]() {
		if len(part.IF_to_allocations) != 0 {
			t.Fatalf("expected empty Participant.IF_to_allocations in standalone mode, got %+v", part.IF_to_allocations)
		}
	}
	for _, dt := range saProcStage.GetInstancesSorted[*process.Data]() {
		if len(dt.IF_to_data_correspondences) != 0 {
			t.Fatalf("expected empty Data.IF_to_data_correspondences in standalone mode, got %+v", dt.IF_to_data_correspondences)
		}
	}
	if svgContainsText(saProcStager.GetSvgStage(), "⇄") || treeContainsText(saProcStager.GetTreeStage(), "⇄") {
		t.Fatal("expected ZERO ⇄ cross-DSM badges in standalone Process SVG and Tree")
	}

	// 4c. Standalone delete emits nil tombstone without touching stage_archi.go, and SquashDirectory cleans up
	saResARTAS := saProcStage.GetInstancesMapByName[*process.Resource]()["ARTAS Multi-Radar Tracker"]
	saResARTAS.Unstage(saProcStage)
	saProcStage.Clean()
	saProcStage.Commit()
	if err := saProcStage.MarshallDirectory(persistDir); err != nil {
		t.Fatalf("standalone Process MarshallDirectory after delete failed: %v", err)
	}
	corrAfterBytes, _ := os.ReadFile(filepath.Join(persistDir, "stage_archi.go"))
	if string(corrAfterBytes) != corrSrc {
		t.Fatal("expected stage_archi.go to remain untouched during standalone Process save")
	}
	procTombBytes, _ := os.ReadFile(filepath.Join(persistDir, "stage_process.go"))
	if !strings.Contains(string(procTombBytes), "// Deprecated: unstaged") {
		t.Fatal("expected // Deprecated: unstaged nil tombstone in stage_process.go")
	}
	cmdBuildTomb := exec.Command("go", "build", "./...")
	cmdBuildTomb.Dir = persistDir
	if out, err := cmdBuildTomb.CombinedOutput(); err != nil {
		t.Fatalf("persisted directory with nil tombstone failed go build: %v\n%s", err, string(out))
	}

	reopened := archi.NewStage("reopened")
	if err := reopened.ParseAstDirectory(persistDir, true); err != nil {
		t.Fatalf("reopened ParseAstDirectory failed: %v", err)
	}
	if err := reopened.SquashDirectory(persistDir); err != nil {
		t.Fatalf("SquashDirectory failed: %v", err)
	}
	procSquashedBytes, _ := os.ReadFile(filepath.Join(persistDir, "stage_process.go"))
	if strings.Contains(string(procSquashedBytes), "Deprecated: unstaged") {
		t.Fatal("expected SquashDirectory to purge nil tombstone")
	}

	// -------------------------------------------------------------------------
	// 5. Single-Pass Live Refresh When Direct Edit Occurs in Embedded Base Stage
	// -------------------------------------------------------------------------
	corrTreeBR := tree_controllers.GetController().Map_BackRepos["archi-tree"]
	structTreeBR := tree_controllers.GetController().Map_BackRepos["archi_structure-tree"]
	procTreeBR := tree_controllers.GetController().Map_BackRepos["archi_process-tree"]

	cBefore := corrTreeBR.GetLastCommitFromBackNb()
	sBefore := structTreeBR.GetLastCommitFromBackNb()
	pBefore := procTreeBR.GetLastCommitFromBackNb()

	resFDPS.Name = "Flight Data HA Blade Cluster"
	stack.Stage.ProcessStage.Commit()

	if got := pBefore; procTreeBR.GetLastCommitFromBackNb()-got != 1 {
		t.Fatalf("expected archi_process-tree to commit once, got %d", procTreeBR.GetLastCommitFromBackNb()-got)
	}
	if got := cBefore; corrTreeBR.GetLastCommitFromBackNb()-got != 1 {
		t.Fatalf("expected archi-tree to refresh once, got %d", corrTreeBR.GetLastCommitFromBackNb()-got)
	}
	if got := sBefore; structTreeBR.GetLastCommitFromBackNb()-got != 1 {
		t.Fatalf("expected sibling archi_structure-tree to refresh once, got %d", structTreeBR.GetLastCommitFromBackNb()-got)
	}

	// Materialize in-repo sample files when GONG_MATERIALIZE_SAMPLE=1
	if os.Getenv("GONG_MATERIALIZE_SAMPLE") == "1" {
		matStack := level1stack.NewLevel1Stack("archi", "", "", true, true, true)
		archi.PopulateSampleATCCStage(matStack.Stage)
		_ = archi.NewStager(matStack.R, matStack.Stage, matStack.Probe)
		matStack.Stage.Commit()
		matStack.Stage.Squash()

		atccDir := filepath.Clean("../cmd/archi/data/atcc")
		_ = os.RemoveAll(atccDir)
		if err := matStack.Stage.MarshallDirectory(atccDir, true); err != nil {
			t.Fatalf("materializing %s failed: %v", atccDir, err)
		}
		singleStage := filepath.Clean("../cmd/archi/data/stage.go")
		matStack.Stage.MarshallFile(singleStage, "main")
		_ = os.Remove(filepath.Clean("../cmd/archi/data/dummy.go"))
	}
}

func findFormField(t *testing.T, formStage *form.Stage, fieldName string) (*form.FormGroup, *form.FormField) {
	t.Helper()
	for fg := range formStage.FormGroups {
		for _, div := range fg.FormDivs {
			if div.Name == fieldName && len(div.FormFields) > 0 {
				return fg, div.FormFields[0]
			}
		}
	}
	t.Fatalf("expected FormField %q in formStage", fieldName)
	return nil, nil
}

func TestArchiProbe_FollowsFieldFormatDirectives(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("archi_form_directives", "", "", true, true, true, true)
	archi.PopulateSampleATCCStage(stack.Stage)
	_ = archi.NewStager(stack.R, stack.Stage, stack.Probe)
	stack.Stage.Commit()

	// 1. Embedded Structure Note: Name and Description must be textareas (//gong:text)
	sNote := (&structure.Note{
		Name:        "Initial Structure Note",
		Description: "Initial Structure Description",
	}).Stage(stack.Stage.StructureStage)
	stack.Stage.StructureStage.Commit()

	stack.Probe.FillUpFormFromGongstruct(sNote, "Note")
	fg, nameField := findFormField(t, stack.Probe.GetFormStage(), "Name")
	if nameField.FormFieldString == nil || !nameField.FormFieldString.IsTextArea {
		t.Fatalf("expected structure.Note.Name to have IsTextArea=true in archi probe, got %+v", nameField.FormFieldString)
	}
	_, descField := findFormField(t, stack.Probe.GetFormStage(), "Description")
	if descField.FormFieldString == nil || !descField.FormFieldString.IsTextArea {
		t.Fatalf("expected structure.Note.Description to have IsTextArea=true in archi probe, got %+v", descField.FormFieldString)
	}

	// Verify multiline edits round-trip cleanly on save
	nameField.FormFieldString.Value = "Line 1\nLine 2"
	descField.FormFieldString.Value = "Desc Line 1\nDesc Line 2"
	stack.Probe.GetFormStage().Commit()
	fg.OnSave.OnSave()

	if sNote.Name != "Line 1\nLine 2" || sNote.Description != "Desc Line 1\nDesc Line 2" {
		t.Fatalf("expected multiline Note edits to persist on save, got Name=%q Description=%q", sNote.Name, sNote.Description)
	}

	// 2. Embedded Process Note: Name and Description must also be textareas
	pNote := (&process.Note{
		Name:        "Process Note",
		Description: "Process Desc",
	}).Stage(stack.Stage.ProcessStage)
	stack.Stage.ProcessStage.Commit()

	stack.Probe.FillUpFormFromGongstruct(pNote, "Note")
	_, pNameField := findFormField(t, stack.Probe.GetFormStage(), "Name")
	if pNameField.FormFieldString == nil || !pNameField.FormFieldString.IsTextArea {
		t.Fatalf("expected process.Note.Name to have IsTextArea=true in archi probe")
	}
	_, pDescField := findFormField(t, stack.Probe.GetFormStage(), "Description")
	if pDescField.FormFieldString == nil || !pDescField.FormFieldString.IsTextArea {
		t.Fatalf("expected process.Note.Description to have IsTextArea=true in archi probe")
	}

	// 3. Local Archi ResourceAllocation: Name and Rationale are textareas
	alloc := stack.Stage.GetInstancesMapByName[*archi.ResourceAllocation]()["Alloc_FlightDataChain"]
	if alloc == nil {
		t.Fatal("expected sample ResourceAllocation Alloc_FlightDataChain")
	}
	stack.Probe.FillUpFormFromGongstruct(alloc, "ResourceAllocation")
	_, allocNameField := findFormField(t, stack.Probe.GetFormStage(), "Name")
	if allocNameField.FormFieldString == nil || !allocNameField.FormFieldString.IsTextArea {
		t.Fatalf("expected archi.ResourceAllocation.Name to have IsTextArea=true")
	}
	_, rationaleField := findFormField(t, stack.Probe.GetFormStage(), "Rationale")
	if rationaleField.FormFieldString == nil || !rationaleField.FormFieldString.IsTextArea {
		t.Fatalf("expected archi.ResourceAllocation.Rationale to have IsTextArea=true")
	}

	// 4. Bespoke width/height directives on embedded Structure Data.SVG_Path (//gong:width 600 gong:height 300), while Acronym stays single-line
	sData := stack.Stage.StructureStage.GetInstancesMapByName[*structure.Data]()["ASTERIX Cat048 Target Report"]
	if sData == nil {
		t.Fatal("expected sample structure.Data")
	}
	stack.Probe.FillUpFormFromGongstruct(sData, "Data")
	_, acronymField := findFormField(t, stack.Probe.GetFormStage(), "Acronym")
	if acronymField.FormFieldString == nil || acronymField.FormFieldString.IsTextArea {
		t.Fatalf("expected structure.Data.Acronym to have IsTextArea=false")
	}
	_, svgPathField := findFormField(t, stack.Probe.GetFormStage(), "SVG_Path")
	if !svgPathField.HasBespokeWidth || svgPathField.BespokeWidthPx != 600 || !svgPathField.HasBespokeHeight || svgPathField.BespokeHeightPx != 300 {
		t.Fatalf("expected structure.Data.SVG_Path bespoke dimensions 600x300, got width=(%v,%d) height=(%v,%d)",
			svgPathField.HasBespokeWidth, svgPathField.BespokeWidthPx, svgPathField.HasBespokeHeight, svgPathField.BespokeHeightPx)
	}
}

func TestIssue1570_BidirectionalMapping_ArrowDirection_MovableNodes_AndExportNames(t *testing.T) {
	persistDir := filepath.Join(t.TempDir(), "radar_bundle")
	if err := os.MkdirAll(persistDir, 0o755); err != nil {
		t.Fatal(err)
	}

	stack := level1stack.NewLevel1StackDelta("archi_1570", "", persistDir, true, true, true, true)
	stager := archi.NewStager(stack.R, stack.Stage, stack.Probe)

	sStage := stack.Stage.StructureStage
	pStage := stack.Stage.ProcessStage

	// Create unmapped Structure and Process elements ("Radar Type 1" and "Plot")
	sysRadar := (&structure.System{Name: "Radar Type 1"}).Stage(sStage)
	sDataPlot := (&structure.Data{Name: "Plot"}).Stage(sStage)
	sStage.Commit()

	resRadar := (&process.Resource{Name: "Radar Type 1"}).Stage(pStage)
	pDataPlot := (&process.Data{Name: "Plot"}).Stage(pStage)
	pStage.Commit()

	findTreeNode := func(substr string) *tree.Node {
		for _, n := range stager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
			if n.Name == substr && n.HasCheckboxButton {
				return n
			}
		}
		return nil
	}

	// -------------------------------------------------------------------------
	// 1. Place unmapped Structure & Process elements onto DiagramArchi via tree checkboxes
	//    and map Structure -> Process AND Process -> Structure via Alt+drag (onUpdateSVG)
	// -------------------------------------------------------------------------
	for _, nodeName := range []string{"System: Radar Type 1", "Data: Plot", "Resource: Radar Type 1"} {
		chk := findTreeNode(nodeName)
		if chk == nil || chk.OnIsCheckedChanged == nil {
			t.Fatalf("expected checkable diagram node %q in Archi tree", nodeName)
		}
		chk.OnIsCheckedChanged(true)
	}
	// Note: there are two "Data: Plot" nodes (one under Process Elements, one under Structure Elements)
	for _, n := range stager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == "Data: Plot" && n.HasCheckboxButton && !n.IsChecked && n.OnIsCheckedChanged != nil {
			n.OnIsCheckedChanged(true)
		}
	}

	findNodeRectByNamePrefix := func(prefix string) *svg.Rect {
		for _, layer := range stager.GetSvgObject().Layers {
			if layer.Name != "PivotAndEndpointNodes" {
				continue
			}
			for _, r := range layer.Rects {
				for _, txt := range r.RectAnchoredTexts {
					if strings.Contains(txt.Content, prefix) {
						return r
					}
				}
			}
		}
		return nil
	}

	procResRect := findNodeRectByNamePrefix("«Process Resource»")
	structSysRect := findNodeRectByNamePrefix("«Structure System»")
	procDataRect := findNodeRectByNamePrefix("«Process Data»")
	structDataRect := findNodeRectByNamePrefix("«Structure Data»")
	if procResRect == nil || structSysRect == nil || procDataRect == nil || structDataRect == nil {
		t.Fatalf("expected all 4 unmapped endpoint rects on diagram, got procRes=%v structSys=%v procData=%v structData=%v",
			procResRect, structSysRect, procDataRect, structDataRect)
	}

	// Alt+drag from Structure System -> Process Resource (Structure to Process!)
	frontSvg1 := *stager.GetSvgObject()
	frontSvg1.DrawingState = svg.NOT_DRAWING_LINK
	frontSvg1.StartRect = structSysRect
	frontSvg1.EndRect = procResRect
	stager.GetSvgObject().DrawingState = svg.DRAWING_LINK
	if stager.GetSvgObject().OnUpdate == nil {
		t.Fatal("expected svgObject.OnUpdate to be wired for Alt+drag mapping")
	}
	stager.GetSvgObject().OnUpdate(&frontSvg1)

	if len(sysRadar.IF_to_allocations) != 1 || len(resRadar.IF_to_allocations) != 1 {
		t.Fatalf("expected Structure->Process Alt+drag to wire ResourceAllocation, got sys=%d res=%d",
			len(sysRadar.IF_to_allocations), len(resRadar.IF_to_allocations))
	}

	// Alt+drag from Process Data -> Structure Data (Process to Structure!)
	procDataRect = findNodeRectByNamePrefix("«Process Data»")
	structDataRect = findNodeRectByNamePrefix("«Structure Data»")
	frontSvg2 := *stager.GetSvgObject()
	frontSvg2.DrawingState = svg.NOT_DRAWING_LINK
	frontSvg2.StartRect = procDataRect
	frontSvg2.EndRect = structDataRect
	stager.GetSvgObject().DrawingState = svg.DRAWING_LINK
	stager.GetSvgObject().OnUpdate(&frontSvg2)

	if len(sDataPlot.IF_to_data_correspondences) != 1 || len(pDataPlot.IF_to_data_correspondences) != 1 {
		t.Fatalf("expected Process->Structure Alt+drag to wire DataCorrespondence, got sData=%d pData=%d",
			len(sDataPlot.IF_to_data_correspondences), len(pDataPlot.IF_to_data_correspondences))
	}

	// Also verify Tree bidirectional folders ("Structure -> Process Mappings" & "Process -> Structure Mappings")
	// and Unified Probe reverse-slice editing on *structure.System
	sysAux := (&structure.System{Name: "Backup Radar"}).Stage(sStage)
	sStage.Commit()
	stack.Probe.FillUpFormFromGongstruct(sysAux, "System")
	var revDiv *form.FormDiv
	var sysFormGroup *form.FormGroup
	for fg := range stack.Probe.GetFormStage().FormGroups {
		sysFormGroup = fg
		for _, div := range fg.FormDivs {
			if div.Name == "models.ResourceAllocation:StructureSystems" {
				revDiv = div
			}
		}
	}
	if revDiv == nil || revDiv.FormEditAssocButton == nil {
		t.Fatal("expected editable reverse-slice FormEditAssocButton 'models.ResourceAllocation:StructureSystems' on structure.System form")
	}
	revDiv.FormEditAssocButton.AssociationStorage = "[0]"
	stack.Probe.GetFormStage().Commit()
	sysFormGroup.OnSave.OnSave()
	if len(sysAux.IF_to_allocations) != 1 {
		t.Fatalf("expected reverse-slice save on structure.System to link ResourceAllocation, got %d", len(sysAux.IF_to_allocations))
	}
	// Unlink Backup Radar via Process -> Structure Mappings tree checkbox
	for _, n := range stager.GetTreeStage().GetInstancesSorted[*tree.Node]() {
		if n.Name == "Resource: Radar Type 1" && !n.HasCheckboxButton {
			for _, child := range n.Children {
				if child.Name == "Structure System: Backup Radar" && child.IsChecked && child.OnIsCheckedChanged != nil {
					child.OnIsCheckedChanged(false)
				}
			}
		}
	}
	if len(sysAux.IF_to_allocations) != 0 {
		t.Fatalf("expected unchecking in Process -> Structure Mappings tree to unlink Backup Radar, got %d", len(sysAux.IF_to_allocations))
	}
	sysAux.Unstage(sStage)
	sStage.Clean()
	sStage.Commit()

	// -------------------------------------------------------------------------
	// 2. Verify Arrows Originate FROM the Correspondence (not left-to-right)
	// -------------------------------------------------------------------------
	allocRect := findNodeRectByNamePrefix("«Realizes»")
	corrRect := findNodeRectByNamePrefix("«Equivalent»")
	procResRect = findNodeRectByNamePrefix("«Process Resource»")
	structSysRect = findNodeRectByNamePrefix("«Structure System»")
	procDataRect = findNodeRectByNamePrefix("«Process Data»")
	structDataRect = findNodeRectByNamePrefix("«Structure Data»")

	linksChecked := 0
	for _, layer := range stager.GetSvgObject().Layers {
		if layer.Name != "CorrespondenceLinks" {
			continue
		}
		for _, lnk := range layer.Links {
			if !lnk.HasEndArrow {
				t.Fatalf("expected HasEndArrow=true on link %q", lnk.Name)
			}
			if lnk.Start != allocRect && lnk.Start != corrRect {
				t.Fatalf("expected link %q to start FROM a correspondence rect, got Start=%q", lnk.Name, lnk.Start.Name)
			}
			switch lnk.End {
			case procResRect, procDataRect:
				if lnk.CornerOffsetRatio >= 0 {
					t.Fatalf("expected negative CornerOffsetRatio for leftward link %q to Process endpoint, got %f", lnk.Name, lnk.CornerOffsetRatio)
				}
				linksChecked++
			case structSysRect, structDataRect:
				if lnk.CornerOffsetRatio <= 1.0 {
					t.Fatalf("expected CornerOffsetRatio > 1.0 for rightward link %q to Structure endpoint, got %f", lnk.Name, lnk.CornerOffsetRatio)
				}
				linksChecked++
			default:
				t.Fatalf("unexpected link End %q", lnk.End.Name)
			}
		}
	}
	if linksChecked != 4 {
		t.Fatalf("expected 4 correspondence-originating links, checked %d", linksChecked)
	}

	// -------------------------------------------------------------------------
	// 3. Verify Backdrop is Click-Through (zero background Rects) & ALL Diagram Objects Move
	// -------------------------------------------------------------------------
	for _, layer := range stager.GetSvgObject().Layers {
		if layer.Name == "Background" && len(layer.Rects) != 0 {
			t.Fatalf("expected 0 svg.Rects in Background layer (must use click-through Paths/Texts), got %d", len(layer.Rects))
		}
		if layer.Name == "PivotAndEndpointNodes" {
			for _, r := range layer.Rects {
				if !r.CanMoveHorizontaly || !r.CanMoveVerticaly || r.OnMove == nil || r.OnResize == nil {
					t.Fatalf("expected rect %q to be movable and resizable in diagram", r.Name)
				}
			}
		}
	}

	// Drag Process Resource card, Correspondence card, and Structure System card
	movedProcRes := *procResRect
	movedProcRes.X = 72
	movedProcRes.Y = 140
	procResRect.OnAfterUpdate(stager.GetSvgStage(), procResRect, &movedProcRes)

	movedAlloc := *allocRect
	movedAlloc.X = 510
	movedAlloc.Y = 135
	allocRect.OnAfterUpdate(stager.GetSvgStage(), allocRect, &movedAlloc)

	movedStructSys := *structSysRect
	movedStructSys.X = 960
	movedStructSys.Y = 145
	structSysRect.OnAfterUpdate(stager.GetSvgStage(), structSysRect, &movedStructSys)

	stager.RefreshViews()
	if got := findNodeRectByNamePrefix("«Process Resource»"); got == nil || got.X != 72 || got.Y != 140 {
		t.Fatalf("expected moved Process Resource rect at (72, 140), got %+v", got)
	}
	if got := findNodeRectByNamePrefix("«Realizes»"); got == nil || got.X != 510 || got.Y != 135 {
		t.Fatalf("expected moved ResourceAllocation rect at (510, 135), got %+v", got)
	}
	if got := findNodeRectByNamePrefix("«Structure System»"); got == nil || got.X != 960 || got.Y != 145 {
		t.Fatalf("expected moved Structure System rect at (960, 145), got %+v", got)
	}

	// -------------------------------------------------------------------------
	// 4. Verify Persisted Files Initialize Name on Package-Level E__ Hooks
	// -------------------------------------------------------------------------
	archiBytes, err := os.ReadFile(filepath.Join(persistDir, "stage_archi.go"))
	if err != nil {
		t.Fatal(err)
	}
	structBytes, err := os.ReadFile(filepath.Join(persistDir, "stage_structure.go"))
	if err != nil {
		t.Fatal(err)
	}
	procBytes, err := os.ReadFile(filepath.Join(persistDir, "stage_process.go"))
	if err != nil {
		t.Fatal(err)
	}

	for fileLabel, check := range map[string]struct {
		src  string
		want []string
	}{
		"stage_archi.go": {
			src: string(archiBytes),
			want: []string{
				"var E__archi__ResourceAllocation_000000 = &archi.ResourceAllocation{Name: `Radar Type 1`}",
				"var E__archi__DataCorrespondence_000000 = &archi.DataCorrespondence{Name: `Plot`}",
			},
		},
		"stage_structure.go": {
			src: string(structBytes),
			want: []string{
				"var E__structure__System_000000 = &structure.System{Name: `Radar Type 1`}",
				"var E__structure__Data_000000 = &structure.Data{Name: `Plot`}",
			},
		},
		"stage_process.go": {
			src: string(procBytes),
			want: []string{
				"var E__process__Resource_000000 = &process.Resource{Name: `Radar Type 1`}",
				"var E__process__Data_000000 = &process.Data{Name: `Plot`}",
			},
		},
	} {
		for _, needle := range check.want {
			if !strings.Contains(check.src, needle) {
				t.Fatalf("expected %s to contain human-readable Name initializer %q, got:\n%s", fileLabel, needle, check.src)
			}
		}
	}
}

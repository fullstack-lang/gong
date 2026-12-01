package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportHooksReverseInterfacesTombstonesSquashAndDataImports(t *testing.T) {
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

	wsDir := filepath.Join(tmp, "mdsm_ws")
	wsGoMod := "module github.com/example/mdsm_ws\n\n" + sharedDepsBlock +
		"\nrequire github.com/fullstack-lang/gong v0.0.0\nreplace github.com/fullstack-lang/gong => " + repoRoot + "\n"

	writeWorkspaceFiles(t, wsDir, map[string]string{
		"go.mod": wsGoMod,
		"go.sum": string(rootGoSumBytes),
		"dsm/structure/go/models/models_abstract.go": `package models

type IF_to_allocation interface {
	GetName() string
}

type IF_to_scenario interface {
	GetScenarioTag() string
}

// gong:export
type System struct {
	Name string
	AbstractTypeFields
	IF_to_allocation IF_to_allocation
	IF_to_scenarios  []IF_to_scenario
}

type DiagramStructure struct {
	Name string
	Systems []*System
}
`,
		"dsm/process/go/models/models_abstract.go": `package models

type IF_to_allocation interface {
	GetName() string
}

//gong:export
type Resource struct {
	Name string
	AbstractTypeFields
	IF_to_allocation IF_to_allocation
}
`,
		"dsm/composite/go/models/models_abstract.go": `package models

import (
	process "github.com/example/mdsm_ws/dsm/process/go/models"
	structure "github.com/example/mdsm_ws/dsm/structure/go/models"
)

// gong:export
type Allocation struct {
	Name string
	AbstractTypeFields

	TargetSystem    *structure.System
	TargetResources []*process.Resource
}

type ScenarioTrace struct {
	Name string
	Tag  string
	Systems []*structure.System
}

func (s *ScenarioTrace) GetScenarioTag() string {
	return s.Tag
}
`,
	})

	runCmdInDir(t, filepath.Join(wsDir, "dsm/structure/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")
	runCmdInDir(t, filepath.Join(wsDir, "dsm/process/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")
	runCmdInDir(t, filepath.Join(wsDir, "dsm/composite/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")

	// Build composite probe CLI binary to test CLI `squash` subcommand end-to-end as well
	compProbeBin := filepath.Join(tmp, "bin", "comp_probe")
	runCmdInDir(t, wsDir, nil, "go", "build", "-o", compProbeBin, "./dsm/composite/go/models/probe/cmd/probe")

	writeWorkspaceFiles(t, wsDir, map[string]string{
		"dsm/composite/go/tests/mdsm_lifecycle_test.go": `package tests

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	comp_embed "github.com/example/mdsm_ws/dsm/composite/go"
	composite "github.com/example/mdsm_ws/dsm/composite/go/models"
	comp_probe "github.com/example/mdsm_ws/dsm/composite/go/models/probe"
	process "github.com/example/mdsm_ws/dsm/process/go/models"
	struct_embed "github.com/example/mdsm_ws/dsm/structure/go"
	structure "github.com/example/mdsm_ws/dsm/structure/go/models"
	struct_probe "github.com/example/mdsm_ws/dsm/structure/go/models/probe"
)

func TestExportHooksOrderIndependentStageAPIReverseIFsTombstonesSquashAndDataImports(t *testing.T) {
	// -------------------------------------------------------------------------
	// 1. Live Reverse IF wiring, reassignment, and Probe read-only display
	// -------------------------------------------------------------------------
	stage := composite.NewStage("mdsm")
	sysAlpha := (&structure.System{Name: "Sys_Alpha"}).Stage(stage.StructureStage)
	sysBeta := (&structure.System{Name: "Sys_Beta"}).Stage(stage.StructureStage)
	diagMain := (&structure.DiagramStructure{Name: "Main_Diagram", Systems: []*structure.System{sysAlpha, sysBeta}}).Stage(stage.StructureStage)
	_ = diagMain

	resA := (&process.Resource{Name: "Res_A"}).Stage(stage.ProcessStage)
	resB := (&process.Resource{Name: "Res_B"}).Stage(stage.ProcessStage)

	alloc0 := (&composite.Allocation{
		Name:            "Alloc_Primary",
		TargetSystem:    sysAlpha,
		TargetResources: []*process.Resource{resA, resB},
	}).Stage(stage)
	alloc1 := (&composite.Allocation{
		Name:         "Alloc_ToBeBroken",
		TargetSystem: sysBeta,
	}).Stage(stage)
	scen := (&composite.ScenarioTrace{
		Name:    "Scen_Nominal",
		Tag:     "NOMINAL",
		Systems: []*structure.System{sysAlpha},
	}).Stage(stage)
	_ = alloc1
	_ = scen

	stage.Commit()

	if sysAlpha.IF_to_allocation == nil || sysAlpha.IF_to_allocation.GetName() != "Alloc_Primary" {
		t.Fatalf("expected sysAlpha.IF_to_allocation == Alloc_Primary, got %v", sysAlpha.IF_to_allocation)
	}
	if len(sysAlpha.IF_to_scenarios) != 1 || sysAlpha.IF_to_scenarios[0].GetScenarioTag() != "NOMINAL" {
		t.Fatalf("expected sysAlpha.IF_to_scenarios == [NOMINAL], got %+v", sysAlpha.IF_to_scenarios)
	}
	if resA.IF_to_allocation == nil || resA.IF_to_allocation.GetName() != "Alloc_Primary" {
		t.Fatalf("expected resA.IF_to_allocation == Alloc_Primary, got %v", resA.IF_to_allocation)
	}

	// Test live pointer reassignment clears stale reverse IF and wires new target
	alloc0.TargetSystem = sysBeta
	stage.Commit()
	if sysAlpha.IF_to_allocation != nil {
		t.Fatalf("expected sysAlpha.IF_to_allocation to clear to nil after reassignment, got %v", sysAlpha.IF_to_allocation)
	}
	alloc0.TargetSystem = sysAlpha
	stage.Commit()

	// Verify Composed Probe renders IF_to_allocation read-only (IsDisabled == true) when non-nil
	compMux := http.NewServeMux()
	cp := comp_probe.NewProbe(compMux, comp_embed.GoModelsDir, comp_embed.GoDiagramsDir, true, stage)
	comp_probe.FillUpFormFromGongstruct(sysAlpha, cp)
	foundReadOnlyIF := false
	for g := range cp.GetFormStage().FormGroups {
		for _, div := range g.FormDivs {
			if div.Name == "IF_to_allocation" && len(div.FormFields) == 1 {
				ff := div.FormFields[0]
				if ff.IsDisabled && ff.FormFieldString != nil && ff.FormFieldString.Value == "Alloc_Primary" {
					foundReadOnlyIF = true
				}
			}
		}
	}
	if !foundReadOnlyIF {
		t.Fatalf("expected Composed Probe to display IF_to_allocation as read-only FormFieldString='Alloc_Primary'")
	}

	// -------------------------------------------------------------------------
	// 2. Per-Stage Directory Persistence & Order-Independent Stage<Model>() API
	// -------------------------------------------------------------------------
	dataDir := filepath.Join(t.TempDir(), "system_bundle")
	if err := stage.MarshallDirectory(dataDir); err != nil {
		t.Fatalf("MarshallDirectory failed: %v", err)
	}

	structBytes, err := os.ReadFile(filepath.Join(dataDir, "stage_structure.go"))
	if err != nil {
		t.Fatalf("read stage_structure.go: %v", err)
	}
	structSrc := string(structBytes)
	if !strings.Contains(structSrc, "var E__structure__System_000000 = &structure.System{Name: ` + "`" + `Sys_Alpha` + "`" + `}") ||
		!strings.Contains(structSrc, "var E__structure__System_000001 = &structure.System{Name: ` + "`" + `Sys_Beta` + "`" + `}") {
		t.Fatalf("expected E__structure__System hooks in stage_structure.go:\n%s", structSrc)
	}
	if strings.Contains(structSrc, "E__structure__DiagramStructure") {
		t.Fatalf("non-exported DiagramStructure must NOT emit E__ hook:\n%s", structSrc)
	}
	if strings.Contains(structSrc, "IF_to_allocation") {
		t.Fatalf("base stage_structure.go must leave reverse IF_to_allocation untouched:\n%s", structSrc)
	}

	compBytesBefore, err := os.ReadFile(filepath.Join(dataDir, "stage_composite.go"))
	if err != nil {
		t.Fatalf("read stage_composite.go: %v", err)
	}
	compSrcBefore := string(compBytesBefore)
	if !strings.Contains(compSrcBefore, "if E__structure__System_000000 != nil") ||
		!strings.Contains(compSrcBefore, "E__structure__System_000000.IF_to_allocation =") {
		t.Fatalf("expected guarded static reverse IF wiring in stage_composite.go:\n%s", compSrcBefore)
	}

	// Verify compiled Go Stage<Model>() API works in ANY invocation order (Composite BEFORE Structure/Process, and vice versa)
	orderTestSrc := ` + "`" + `package data

import (
	"testing"

	composite "github.com/example/mdsm_ws/dsm/composite/go/models"
	structure "github.com/example/mdsm_ws/dsm/structure/go/models"
)

func TestOrderIndependentStageFunctions(t *testing.T) {
	// Reverse order: StageComposite FIRST, then StageStructure & StageProcess!
	sRev := composite.NewStage("rev")
	StageComposite(sRev)
	StageProcess(sRev.ProcessStage)
	StageStructure(sRev.StructureStage)

	sysMap := sRev.StructureStage.GetInstancesMapByName[*structure.System]()
	alpha := sysMap["Sys_Alpha"]
	if alpha == nil {
		t.Fatal("expected Sys_Alpha in GetInstancesMapByName after StageStructure")
	}
	if alpha.IF_to_allocation == nil || alpha.IF_to_allocation.GetName() != "Alloc_Primary" {
		t.Fatalf("expected reverse IF preserved when StageComposite ran BEFORE StageStructure, got %v", alpha.IF_to_allocation)
	}
	if len(alpha.IF_to_scenarios) != 1 || alpha.IF_to_scenarios[0].GetScenarioTag() != "NOMINAL" {
		t.Fatalf("expected slice reverse IF preserved in reverse call order, got %+v", alpha.IF_to_scenarios)
	}

	// Forward order: StageStructure & StageProcess FIRST, then StageComposite!
	sFwd := composite.NewStage("fwd")
	StageStructure(sFwd.StructureStage)
	StageProcess(sFwd.ProcessStage)
	StageComposite(sFwd)

	alphaFwd := sFwd.StructureStage.GetInstancesMapByName[*structure.System]()["Sys_Alpha"]
	if alphaFwd == nil || alphaFwd.IF_to_allocation == nil || alphaFwd.IF_to_allocation.GetName() != "Alloc_Primary" {
		t.Fatalf("expected reverse IF populated in forward call order, got %v", alphaFwd)
	}
}
` + "`" + `
	if err := os.WriteFile(filepath.Join(dataDir, "order_test.go"), []byte(orderTestSrc), 0o644); err != nil {
		t.Fatalf("write order_test.go: %v", err)
	}
	cmdOrder := exec.Command("go", "test", "-v", "./...")
	cmdOrder.Dir = dataDir
	if out, err := cmdOrder.CombinedOutput(); err != nil {
		t.Fatalf("order-independent Stage<Model>() compiled test failed: %v\n%s", err, string(out))
	}
	_ = os.Remove(filepath.Join(dataDir, "order_test.go"))

	// -------------------------------------------------------------------------
	// 3. Standalone Base DSM Mode: empty reverse IFs + nil Tombstone on delete
	// -------------------------------------------------------------------------
	standaloneStruct := structure.NewStage("standalone_struct")
	if err := standaloneStruct.ParseAstDirectory(dataDir, true); err != nil {
		t.Fatalf("standalone ParseAstDirectory failed: %v", err)
	}
	saAlpha := standaloneStruct.GetInstancesMapByName[*structure.System]()["Sys_Alpha"]
	saBeta := standaloneStruct.GetInstancesMapByName[*structure.System]()["Sys_Beta"]
	if saAlpha == nil || saBeta == nil {
		t.Fatal("expected Sys_Alpha and Sys_Beta in standalone structure stage")
	}
	if saAlpha.IF_to_allocation != nil {
		t.Fatalf("expected reverse IF_to_allocation to be nil in standalone mode, got %v", saAlpha.IF_to_allocation)
	}

	// Verify standalone Base Probe hides nil reverse IF (and shows disabled when non-nil)
	saMux := http.NewServeMux()
	sp := struct_probe.NewProbe(saMux, struct_embed.GoModelsDir, struct_embed.GoDiagramsDir, true, standaloneStruct)
	struct_probe.FillUpFormFromGongstruct(saAlpha, sp)
	for g := range sp.GetFormStage().FormGroups {
		for _, div := range g.FormDivs {
			if div.Name == "IF_to_allocation" {
				t.Fatalf("expected nil reverse IF_to_allocation to be omitted in standalone Base Probe")
			}
		}
	}

	// Delete Sys_Beta (E__structure__System_000001, still referenced by stage_composite.go!)
	// and add Sys_Gamma (must get E__structure__System_000002, never colliding with tombstoned 000001!)
	saBeta.Unstage(standaloneStruct)
	standaloneStruct.Clean()
	sysGamma := (&structure.System{Name: "Sys_Gamma"}).Stage(standaloneStruct)
	_ = sysGamma
	standaloneStruct.Commit()

	if err := standaloneStruct.MarshallDirectory(dataDir); err != nil {
		t.Fatalf("standalone MarshallDirectory after delete failed: %v", err)
	}

	// Verify stage_composite.go was left 100% untouched by standalone structure save
	compBytesAfterStandalone, err := os.ReadFile(filepath.Join(dataDir, "stage_composite.go"))
	if err != nil || string(compBytesAfterStandalone) != compSrcBefore {
		t.Fatalf("expected stage_composite.go to remain untouched during standalone structure save")
	}

	// Verify stage_structure.go emitted // Deprecated: unstaged nil tombstone for E__structure__System_000001
	// and E__structure__System_000002 for Sys_Gamma
	structBytesTomb, err := os.ReadFile(filepath.Join(dataDir, "stage_structure.go"))
	if err != nil {
		t.Fatalf("read stage_structure.go after standalone delete: %v", err)
	}
	structSrcTomb := string(structBytesTomb)
	if !strings.Contains(structSrcTomb, "// Deprecated: unstaged\nvar E__structure__System_000001 *structure.System = nil") {
		t.Fatalf("expected // Deprecated: unstaged nil tombstone in stage_structure.go:\n%s", structSrcTomb)
	}
	if !strings.Contains(structSrcTomb, "var E__structure__System_000002 = &structure.System{Name: "+"` + "`" + `Sys_Gamma` + "`" + `}") {
		t.Fatalf("expected newly created Sys_Gamma to get non-colliding E__structure__System_000002:\n%s", structSrcTomb)
	}

	// Verify dataDir STILL compiles AND runs StageComposite + StageStructure without panicking before composite reopens!
	tombstoneCompileTest := ` + "`" + `package data

import (
	"testing"

	composite "github.com/example/mdsm_ws/dsm/composite/go/models"
)

func TestTombstonedDirectoryStillCompilesAndRuns(t *testing.T) {
	s := composite.NewStage("tomb")
	StageComposite(s)
	StageStructure(s.StructureStage)
	StageProcess(s.ProcessStage)
	broken := s.GetInstancesMapByName[*composite.Allocation]()["Alloc_ToBeBroken"]
	if broken == nil {
		t.Fatal("expected Alloc_ToBeBroken")
	}
	if broken.TargetSystem != nil {
		t.Fatalf("expected broken.TargetSystem == nil from nil tombstone, got %v", broken.TargetSystem)
	}
}
` + "`" + `
	if err := os.WriteFile(filepath.Join(dataDir, "tomb_test.go"), []byte(tombstoneCompileTest), 0o644); err != nil {
		t.Fatalf("write tomb_test.go: %v", err)
	}
	cmdTomb := exec.Command("go", "test", "-v", "./...")
	cmdTomb.Dir = dataDir
	if out, err := cmdTomb.CombinedOutput(); err != nil {
		t.Fatalf("directory with nil tombstone failed go test: %v\n%s", err, string(out))
	}
	_ = os.Remove(filepath.Join(dataDir, "tomb_test.go"))

	// -------------------------------------------------------------------------
	// 4. Simulate gopls rename of E__ hook + Module-Level Squash (API & CLI)
	// -------------------------------------------------------------------------
	for _, fn := range []string{"stage_structure.go", "stage_composite.go"} {
		p := filepath.Join(dataDir, fn)
		b, _ := os.ReadFile(p)
		updated := strings.ReplaceAll(string(b), "E__structure__System_000000", "E__structure__FlightComputer")
		_ = os.WriteFile(p, []byte(updated), 0o644)
	}

	// Copy dataDir to dataDirCLI to also test the generated ` + "`comp_probe squash`" + ` CLI subcommand
	dataDirCLI := filepath.Join(t.TempDir(), "system_bundle_cli")
	_ = os.MkdirAll(dataDirCLI, 0o755)
	if entries, err := os.ReadDir(dataDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				b, _ := os.ReadFile(filepath.Join(dataDir, e.Name()))
				_ = os.WriteFile(filepath.Join(dataDirCLI, e.Name()), b, 0o644)
			}
		}
	}

	reopenedComp := composite.NewStage("reopened")
	if err := reopenedComp.ParseAstDirectory(dataDir, true); err != nil {
		t.Fatalf("reopenedComp.ParseAstDirectory failed: %v", err)
	}
	reBroken := reopenedComp.GetInstancesMapByName[*composite.Allocation]()["Alloc_ToBeBroken"]
	rePrimary := reopenedComp.GetInstancesMapByName[*composite.Allocation]()["Alloc_Primary"]
	if reBroken == nil || reBroken.TargetSystem != nil {
		t.Fatalf("expected Alloc_ToBeBroken.TargetSystem == nil on reopen, got %v", reBroken)
	}
	if rePrimary == nil || rePrimary.TargetSystem == nil || rePrimary.TargetSystem.Name != "Sys_Alpha" {
		t.Fatalf("expected gopls-renamed E__structure__FlightComputer to resolve to Sys_Alpha")
	}

	if err := reopenedComp.SquashDirectory(dataDir); err != nil {
		t.Fatalf("SquashDirectory failed: %v", err)
	}

	squashedStructBytes, _ := os.ReadFile(filepath.Join(dataDir, "stage_structure.go"))
	squashedCompBytes, _ := os.ReadFile(filepath.Join(dataDir, "stage_composite.go"))
	squashedStruct := string(squashedStructBytes)
	squashedComp := string(squashedCompBytes)

	if strings.Contains(squashedStruct, "Deprecated: unstaged") ||
		strings.Contains(squashedStruct, "= nil") ||
		strings.Contains(squashedStruct, "Sys_Beta") ||
		strings.Contains(squashedStruct, "E__structure__System_000002") ||
		!strings.Contains(squashedStruct, "var E__structure__System_000001 = &structure.System{Name: "+"` + "`" + `Sys_Gamma` + "`" + `}") {
		t.Fatalf("expected SquashDirectory to purge nil tombstone and compact Sys_Gamma from 000002 to 000001:\n%s", squashedStruct)
	}
	if strings.Contains(squashedComp, "E__structure__System_000001") || strings.Contains(squashedComp, "E__structure__System_000002") {
		t.Fatalf("expected SquashDirectory to clean dangling reference from stage_composite.go:\n%s", squashedComp)
	}
	if !strings.Contains(squashedStruct, "var E__structure__FlightComputer = &structure.System{Name: "+"` + "`" + `Sys_Alpha` + "`" + `}") ||
		!strings.Contains(squashedComp, "E__structure__FlightComputer") {
		t.Fatalf("expected SquashDirectory to preserve gopls-renamed E__structure__FlightComputer:\n%s", squashedStruct)
	}

	cmdBuildSquashed := exec.Command("go", "build", "./...")
	cmdBuildSquashed.Dir = dataDir
	if out, err := cmdBuildSquashed.CombinedOutput(); err != nil {
		t.Fatalf("go build ./... after SquashDirectory failed: %v\n%s", err, string(out))
	}

	// Test CLI squash subcommand on dataDirCLI
	cliCmd := exec.Command(` + "`" + compProbeBin + "`" + `, "squash", dataDirCLI)
	if out, err := cliCmd.CombinedOutput(); err != nil {
		t.Fatalf("comp_probe squash CLI failed: %v\n%s", err, string(out))
	}
	cliStructBytes, _ := os.ReadFile(filepath.Join(dataDirCLI, "stage_structure.go"))
	if strings.Contains(string(cliStructBytes), "Deprecated: unstaged") {
		t.Fatalf("expected comp_probe squash CLI to purge nil tombstones:\n%s", string(cliStructBytes))
	}

	// -------------------------------------------------------------------------
	// 5. Cross-Module Persistence Data Imports & Dataset DAG Cycle Rejection
	// -------------------------------------------------------------------------
	refDir := filepath.Join(t.TempDir(), "ref_std_library")
	refStructStage := structure.NewStage("ref")
	_ = (&structure.System{Name: "Ref_Standard_Bus"}).Stage(refStructStage)
	if err := refStructStage.MarshallDirectory(refDir); err != nil {
		t.Fatalf("MarshallDirectory(refDir) failed: %v", err)
	}
	// Set explicit module path github.com/example/ref_std_library in refDir/go.mod
	refModBytes, _ := os.ReadFile(filepath.Join(refDir, "go.mod"))
	refModUpdated := strings.Replace(string(refModBytes), "module ref_std_library", "module github.com/example/ref_std_library", 1)
	_ = os.WriteFile(filepath.Join(refDir, "go.mod"), []byte(refModUpdated), 0o644)

	downDir := filepath.Join(t.TempDir(), "downstream_integration")
	downStage := composite.NewStage("downstream")
	if err := downStage.LoadExternalDataDirectory(refDir, "github.com/example/ref_std_library", "ref_std"); err != nil {
		t.Fatalf("LoadExternalDataDirectory failed: %v", err)
	}
	refBus := downStage.StructureStage.GetInstancesMapByName[*structure.System]()["Ref_Standard_Bus"]
	if refBus == nil {
		t.Fatal("expected Ref_Standard_Bus loaded from upstream data module")
	}
	// Also create a local System in downstream to verify zero order/E__ collision with ref_std!
	localSys := (&structure.System{Name: "Local_Mission_System"}).Stage(downStage.StructureStage)
	_ = (&composite.Allocation{
		Name:         "Alloc_To_External_Ref",
		TargetSystem: refBus,
	}).Stage(downStage)
	_ = (&composite.Allocation{
		Name:         "Alloc_To_Local",
		TargetSystem: localSys,
	}).Stage(downStage)
	downStage.Commit()

	if err := downStage.MarshallDirectory(downDir); err != nil {
		t.Fatalf("MarshallDirectory(downDir) failed: %v", err)
	}

	downStructBytes, _ := os.ReadFile(filepath.Join(downDir, "stage_structure.go"))
	if strings.Contains(string(downStructBytes), "Ref_Standard_Bus") {
		t.Fatalf("downstream stage_structure.go must NOT duplicate external Ref_Standard_Bus:\n%s", string(downStructBytes))
	}
	if !strings.Contains(string(downStructBytes), "Local_Mission_System") {
		t.Fatalf("expected Local_Mission_System in downstream stage_structure.go:\n%s", string(downStructBytes))
	}

	downCompBytes, _ := os.ReadFile(filepath.Join(downDir, "stage_composite.go"))
	downCompSrc := string(downCompBytes)
	if !strings.Contains(downCompSrc, "ref_std \"github.com/example/ref_std_library\"") ||
		!strings.Contains(downCompSrc, "ref_std.E__structure__System_000000") {
		t.Fatalf("expected qualified ref_std.E__structure__System_000000 import & ref in stage_composite.go:\n%s", downCompSrc)
	}

	cmdBuildDown := exec.Command("go", "build", "./...")
	cmdBuildDown.Dir = downDir
	if out, err := cmdBuildDown.CombinedOutput(); err != nil {
		t.Fatalf("go build ./... in downstream cross-module persistence dir failed: %v\n%s", err, string(out))
	}

	// Round-trip load downstream_integration via ParseAstDirectory (auto-resolving cross-module import!)
	restoredDown := composite.NewStage("restored_down")
	if err := restoredDown.ParseAstDirectory(downDir, true); err != nil {
		t.Fatalf("ParseAstDirectory(downDir) failed: %v", err)
	}
	restExtAlloc := restoredDown.GetInstancesMapByName[*composite.Allocation]()["Alloc_To_External_Ref"]
	if restExtAlloc == nil || restExtAlloc.TargetSystem == nil || restExtAlloc.TargetSystem.Name != "Ref_Standard_Bus" {
		t.Fatalf("expected Alloc_To_External_Ref.TargetSystem == Ref_Standard_Bus after cross-module AST load, got %+v", restExtAlloc)
	}
	if restExtAlloc.TargetSystem.IF_to_allocation == nil || restExtAlloc.TargetSystem.IF_to_allocation.GetName() != "Alloc_To_External_Ref" {
		t.Fatalf("expected reverse IF on external Ref_Standard_Bus to be wired, got %v", restExtAlloc.TargetSystem.IF_to_allocation)
	}

	// Dataset DAG Cycle Rejection: create two data dirs mutually importing one another
	cycRoot := t.TempDir()
	cycA := filepath.Join(cycRoot, "cyc_a")
	cycB := filepath.Join(cycRoot, "cyc_b")
	_ = os.MkdirAll(cycA, 0o755)
	_ = os.MkdirAll(cycB, 0o755)
	_ = os.WriteFile(filepath.Join(cycA, "go.mod"), []byte("module github.com/example/cyca\n\ngo 1.24\n\nrequire github.com/example/cycb v0.0.0\nreplace github.com/example/cycb => ../cyc_b\n"), 0o644)
	_ = os.WriteFile(filepath.Join(cycA, "stage_structure.go"), []byte("package data\n\nimport _ \"github.com/example/cycb\"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(cycB, "go.mod"), []byte("module github.com/example/cycb\n\ngo 1.24\n\nrequire github.com/example/cyca v0.0.0\nreplace github.com/example/cyca => ../cyc_a\n"), 0o644)
	_ = os.WriteFile(filepath.Join(cycB, "stage_structure.go"), []byte("package data\n\nimport _ \"github.com/example/cyca\"\n"), 0o644)

	cycStage := composite.NewStage("cyc")
	errCyc := cycStage.ParseAstDirectory(cycA, true)
	if errCyc == nil || !strings.Contains(errCyc.Error(), "import cycle") {
		t.Fatalf("expected Dataset DAG import cycle error, got: %v", errCyc)
	}
}
`,
	})

	runCmdInDir(t, wsDir, nil, "go", "test", "-v", "./dsm/composite/go/tests/...")
}

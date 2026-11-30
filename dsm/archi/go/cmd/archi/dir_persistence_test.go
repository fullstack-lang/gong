//go:build !js

package main

import (
	"os"
	"path/filepath"
	"testing"

	atcc_data "github.com/fullstack-lang/gong/dsm/archi/go/cmd/archi/data/atcc"
	"github.com/fullstack-lang/gong/dsm/archi/go/level1stack"
	archi "github.com/fullstack-lang/gong/dsm/archi/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

func TestATCCDirectoryPackageAndCLISkipGoMod(t *testing.T) {
	// 1. Verify in-repo data/atcc directory has no nested go.mod and compiles as a regular Go package
	if _, err := os.Stat(filepath.Join("data", "atcc", "go.mod")); !os.IsNotExist(err) {
		t.Fatalf("data/atcc should not contain a nested go.mod inside the gong repository")
	}

	// Execute compiled Stage* functions in reverse order (Archi -> Process -> Structure)
	stage := archi.NewStage("compiled_atcc")
	atcc_data.StageArchi(stage)
	atcc_data.StageProcess(stage.ProcessStage)
	atcc_data.StageStructure(stage.StructureStage)

	if len(stage.GetInstances()) == 0 || len(stage.ProcessStage.GetInstances()) == 0 || len(stage.StructureStage.GetInstances()) == 0 {
		t.Fatal("expected non-empty instances across all 3 stages from data/atcc")
	}

	partTracker := stage.StructureStage.GetInstancesMapByName[*structure.Part]()["Surveillance Tracker"]
	resARTAS := stage.ProcessStage.GetInstancesMapByName[*process.Resource]()["ARTAS Multi-Radar Tracker"]
	if partTracker == nil || len(partTracker.IF_to_allocations) == 0 {
		t.Fatalf("expected Surveillance Tracker reverse IF_to_allocations to be wired, got %+v", partTracker)
	}
	if resARTAS == nil || len(resARTAS.IF_to_allocations) == 0 {
		t.Fatalf("expected ARTAS Resource reverse IF_to_allocations to be wired, got %+v", resARTAS)
	}

	// 2. Verify level1stack with skipGoMod=true loads data/atcc and saves mutations without creating go.mod
	outDir := filepath.Join(t.TempDir(), "edited_atcc")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	stack := level1stack.NewLevel1StackDelta("archi_test", "data/atcc", outDir, false, false, true, true)
	if _, err := os.Stat(filepath.Join(outDir, "go.mod")); !os.IsNotExist(err) {
		t.Fatal("expected go.mod NOT to be generated when skipGoMod=true")
	}

	_ = (&archi.ResourceAllocation{
		Name:      "Alloc_BackupLink",
		Role:      archi.ALLOC_INTERFACES,
		Rationale: "Added in directory persistence mode.",
	}).Stage(stack.Stage)
	stack.Stage.Commit()

	reloaded := archi.NewStage("reloaded_atcc")
	if err := reloaded.ParseAstDirectory(outDir, true); err != nil {
		t.Fatalf("ParseAstDirectory(outDir) failed: %v", err)
	}
	if reloaded.GetInstancesMapByName[*archi.ResourceAllocation]()["Alloc_BackupLink"] == nil {
		t.Fatal("expected Alloc_BackupLink to be persisted in stage_archi.go")
	}
}

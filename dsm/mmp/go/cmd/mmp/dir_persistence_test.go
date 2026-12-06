//go:build !js

package main

import (
	"os"
	"path/filepath"
	"testing"

	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	fcs_data "github.com/fullstack-lang/gong/dsm/mmp/go/cmd/mmp/data/fcs_mmp"
	"github.com/fullstack-lang/gong/dsm/mmp/go/level1stack"
	mmp "github.com/fullstack-lang/gong/dsm/mmp/go/models"
)

func TestFCSDirectoryPackageAndFullStackProbe(t *testing.T) {
	// 1. Verify in-repo data/fcs_mmp directory has no nested go.mod and compiles as a regular Go package
	if _, err := os.Stat(filepath.Join("data", "fcs_mmp", "go.mod")); !os.IsNotExist(err) {
		t.Fatalf("data/fcs_mmp should not contain a nested go.mod inside the gong repository")
	}

	// Execute compiled Stage* functions in any order (MMP -> Book -> Capture)
	stage := mmp.NewStage("compiled_fcs_mmp")
	fcs_data.StageMmp(stage)
	fcs_data.StageBook(stage.BookStage)
	fcs_data.StageCapture(stage.CaptureStage)
	stage.SyncReverseInterfaces()
	stage.SyncContentCorrespondences()

	if len(stage.GetInstances()) == 0 || len(stage.BookStage.GetInstances()) == 0 || len(stage.CaptureStage.GetInstances()) == 0 {
		t.Fatal("expected non-empty instances across all 3 stages from data/fcs_mmp")
	}

	chiefSH := stage.CaptureStage.GetInstancesMapByName[*capture.Stakeholder]()["Chief Systems Architect"]
	ch1 := stage.BookStage.GetInstancesMapByName[*book.Chapter]()["Stakeholders & Modelling Concerns"]
	if chiefSH == nil || len(chiefSH.IF_to_book_correspondences) == 0 {
		t.Fatalf("expected Chief Systems Architect reverse IF_to_book_correspondences to be wired, got %+v", chiefSH)
	}
	if ch1 == nil {
		t.Fatalf("expected Stakeholders & Modelling Concerns chapter in BookStage")
	}

	// 2. Verify full level1stack + real Probe + Stager with skipGoMod=true
	outDir := filepath.Join(t.TempDir(), "edited_fcs_mmp")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	stack := level1stack.NewLevel1StackDelta("mmp_test", "data/fcs_mmp", outDir, true, false, true, true)
	stager := mmp.NewStager(stack.R, stack.Stage, stack.Probe)
	if stager.GetCaptureStager() == nil || stager.GetBookStager() == nil {
		t.Fatal("expected embedded CaptureStager and BookStager to be initialized")
	}

	_ = (&mmp.ContentCorrespondence{
		Name:      "Additional_Governance_Note",
		Role:      mmp.ROLE_SUMMARIZES,
		Rationale: "Added in directory persistence mode with full StageSet Probe.",
	}).Stage(stack.Stage)
	stack.Stage.Commit()

	if _, err := os.Stat(filepath.Join(outDir, "go.mod")); !os.IsNotExist(err) {
		t.Fatal("expected go.mod NOT to be generated when skipGoMod=true")
	}
}

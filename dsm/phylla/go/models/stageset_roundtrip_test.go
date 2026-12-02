package models

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStageSetUnmarshallStageFile(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_stageset")
	err := stage.ParseAstFile(stagePath, true)
	if err != nil {
		t.Fatalf("failed to parse stage.go with stage: %v", err)
	}

	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	plantCount := len(stage.PlantAbstracts)
	if plantCount == 0 {
		t.Errorf("expected PlantAbstracts in Stage, got 0")
	}

	clockLegacyCount := len(stage.ClocklegacyStage.ClockLegacyAbstracts)
	if clockLegacyCount == 0 {
		t.Errorf("expected ClockLegacyAbstracts in ClocklegacyStage, got 0")
	}

	clockCount := len(stage.ClockStage.ClockAbstracts)
	if clockCount == 0 {
		t.Errorf("expected ClockAbstracts in ClockStage, got 0")
	}

	mirrorCount := len(stage.MirrorStage.MirrorAbstracts)
	if mirrorCount == 0 {
		t.Errorf("expected MirrorAbstracts in MirrorStage, got 0")
	}

	tableCount := len(stage.LowtableStage.TableAbstracts)
	if tableCount == 0 {
		t.Errorf("expected TableAbstracts in LowtableStage, got 0")
	}

	musicCount := len(stage.MusicStage.MusicAbstracts)
	if musicCount == 0 {
		t.Errorf("expected MusicAbstracts in MusicStage, got 0")
	}

	stoolCount := len(stage.StoolStage.StoolAbstracts)
	if stoolCount == 0 {
		t.Errorf("expected StoolAbstracts in StoolStage, got 0")
	}

	sofaCount := len(stage.SofaStage.SofaAbstracts)
	if sofaCount == 0 {
		t.Errorf("expected SofaAbstracts in SofaStage, got 0")
	}

	t.Logf("Successfully unmarshalled Stage: %d plants, %d clockLegacies, %d clocks, %d mirrors, %d tables, %d musics, %d stools",
		plantCount, clockLegacyCount, clockCount, mirrorCount, tableCount, musicCount, stoolCount)

	// Verify VaseTrapezeBasePlateShape and BasePlateHeight
	basePlateCount := len(stage.VaseTrapezeBasePlateShapes)
	if basePlateCount == 0 {
		t.Errorf("expected VaseTrapezeBasePlateShapes in Stage, got 0")
	}

	foundBasePlateHeight := false
	for vase := range stage.TubeVaseAbstracts {
		if vase.BasePlateHeight > 0 {
			foundBasePlateHeight = true
			break
		}
	}
	if !foundBasePlateHeight {
		t.Errorf("expected at least one TubeVaseAbstract with BasePlateHeight > 0")
	}

	// Ensure diagrams have shapes via stager
	stager := NewStagerForTest(stage)
	stager.enforceDiagramShapes()

	for vase := range stage.TubeVaseAbstracts {
		if vase.Name == "Vase Trapeze-TubeVaseAbstract" && vase.CarvedOutTopRingsParameter == 0 {
			vase.CarvedOutTopRingsParameter = 0.2
		}
	}

	tmpStagePath := filepath.Join(t.TempDir(), "stage.go")
	stage.MarshallFile(tmpStagePath, "main")

	// Re-parse and verify roundtrip
	stage2 := NewStage("test_stageset_2")
	err = stage2.ParseAstFile(tmpStagePath, true)
	if err != nil {
		t.Fatalf("failed to re-parse stage.go: %v", err)
	}
	stage2.ComputeReverseMaps()
	stage2.ComputeInstancesNb()
	stage2.ComputeReferenceAndOrders()

	if len(stage2.ClocklegacyStage.ClockLegacyAbstracts) == 0 {
		t.Errorf("roundtrip lost ClockLegacyAbstracts")
	}
	if len(stage2.ClockStage.ClockAbstracts) == 0 {
		t.Errorf("roundtrip lost ClockAbstracts")
	}
	if len(stage2.MirrorStage.MirrorAbstracts) == 0 {
		t.Errorf("roundtrip lost MirrorAbstracts")
	}
	if len(stage2.LowtableStage.TableAbstracts) == 0 {
		t.Errorf("roundtrip lost TableAbstracts")
	}
	if len(stage2.SofaStage.SofaAbstracts) == 0 {
		t.Errorf("roundtrip lost SofaAbstracts")
	}
	if len(stage2.ClockLegacy3DDiagrams) == 0 || len(stage2.Clock3DDiagrams) == 0 || len(stage2.Mirror3DDiagrams) == 0 || len(stage2.Table3DDiagrams) == 0 || len(stage2.Sofa3DDiagrams) == 0 {
		t.Errorf("roundtrip lost one or more 3D diagrams: legacy=%d clock=%d mirror=%d table=%d sofa=%d",
			len(stage2.ClockLegacy3DDiagrams), len(stage2.Clock3DDiagrams), len(stage2.Mirror3DDiagrams), len(stage2.Table3DDiagrams), len(stage2.Sofa3DDiagrams))
	}

	carvedRingCount := len(stage2.CarvedOutVaseTrapezeRingShapes)
	if carvedRingCount == 0 {
		t.Errorf("expected CarvedOutVaseTrapezeRingShapes in Stage, got 0")
	}

	foundCarvedParam := false
	for vase := range stage2.TubeVaseAbstracts {
		if vase.CarvedOutTopRingsParameter > 0 {
			foundCarvedParam = true
			break
		}
	}
	if !foundCarvedParam {
		t.Errorf("expected at least one TubeVaseAbstract with CarvedOutTopRingsParameter > 0")
	}

	foundBulbousParam := false
	for vase := range stage2.TubeVaseAbstracts {
		if vase.BulbousEndAngle > 0 && vase.BulbousStartTangentMagnitude > 0 {
			foundBulbousParam = true
			break
		}
	}
	if !foundBulbousParam {
		t.Errorf("expected at least one TubeVaseAbstract with BulbousEndAngle > 0 and BulbousStartTangentMagnitude > 0")
	}

	for diagram := range stage2.TubeVase3DDiagrams {
		if diagram.Name == "Vase Trapeze-TubeVase3DDiagram" {
			if diagram.VaseTrapezeBasePlateShape == nil {
				t.Errorf("expected VaseTrapeze-TubeVase3DDiagram to have VaseTrapezeBasePlateShape")
			}
			if diagram.CarvedOutVaseTrapezeRingShape == nil {
				t.Errorf("expected VaseTrapeze-TubeVase3DDiagram to have CarvedOutVaseTrapezeRingShape")
			}
			if diagram.CarvedOutTopCurvePlane1Shape == nil {
				t.Errorf("expected VaseTrapeze-TubeVase3DDiagram to have CarvedOutTopCurvePlane1Shape")
			}
			if diagram.CarvedOutBottomCurvePlane1Shape == nil {
				t.Errorf("expected VaseTrapeze-TubeVase3DDiagram to have CarvedOutBottomCurvePlane1Shape")
			}
			if diagram.StackOfRotatedCarvedOutVaseTrapezeRingsShape == nil {
				t.Errorf("expected VaseTrapeze-TubeVase3DDiagram to have StackOfRotatedCarvedOutVaseTrapezeRingsShape")
			}
		}
	}
}

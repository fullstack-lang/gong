package models

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTelescopicStoolBlenderPyFromStage(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_telescopic_stool_blender_stage")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	var stoolPlant *PlantAbstract
	for p := range stage.PlantAbstracts {
		if p.PlantType == TelescopicStool {
			stoolPlant = p
			break
		}
	}
	if stoolPlant == nil || stoolPlant.TubeVaseAbstract == nil {
		t.Fatalf("expected TelescopicStool plant in stage.go")
	}
	if stoolPlant.StackHeight < 8 {
		stoolPlant.StackHeight = 8
	}
	if !stoolPlant.TubeVaseAbstract.IsTopBottomRingsVoidFilled {
		t.Fatalf("expected IsTopBottomRingsVoidFilled=true by default on TelescopicStool")
	}

	pyScript := stager.GenerateTelescopicStoolBlenderPy(stoolPlant)
	if len(pyScript) == 0 {
		t.Fatalf("expected non-empty Blender Python script for %q", stoolPlant.Name)
	}

	requiredTokens := []string{
		"Sleek_Pavilion_Telescopic_Stool",
		"01_Sleek_Pavilion_Architecture",
		"02_Minimalist_Studio_And_Courtyard",
		"03_Phyllotactic_Telescopic_Stools",
		"RING_BOTTOM_VERTS = [",
		"RING_MIDDLE_VERTS = [",
		"RING_TOP_VERTS = [",
		"TELESCOPIC_POSES = {",
		`"extended": {`,
		`"collapsed": {`,
		`"active": {`,
		"EXTENDED_HEIGHT_M = 0.450000",
		"QUICK_LINK_LABEL = ",
		"Phylla_316L_Stainless_QuickLink",
		"Phylla_Machined_Stainless_HexSleeve",
		"Canonical_QuickLink_Loop",
		"Canonical_QuickLink_HexSleeve",
		"Sleek_Honed_Basalt_Terrazzo",
		"Sleek_Warm_Travertine_Microcement",
		"Sleek_Smoked_Walnut_Louvers",
		"_sleek_telescopic_stool.png",
	}
	for _, tok := range requiredTokens {
		if !strings.Contains(pyScript, tok) {
			t.Errorf("expected TelescopicStool Blender script to contain %q", tok)
		}
	}

	tmpPyPath := filepath.Join("/tmp", "phylla_telescopic_stool_sleek.py")
	if err := os.WriteFile(tmpPyPath, []byte(pyScript), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", tmpPyPath, err)
	}

	// Verify intermediate RotationRatio and multi-tone ColorCombination propagate into script
	stoolPlant.TubeVaseAbstract.RotationRatio = 0.62
	stoolPlant.TubeVaseAbstract.ColorCombination = 7
	stoolPlant.TubeVaseAbstract.Transparency = 0.25
	pyMid := stager.GenerateTelescopicStoolBlenderPy(stoolPlant)
	for _, tok := range []string{
		"ACTIVE_ROTATION_RATIO = 0.620000",
		"COLOR_COMBINATION = 7",
		"TRANSPARENCY = 0.2500",
		"#2b3a4a",
		"#e07a5f",
		"#e9c46a",
		"#457b63",
	} {
		if !strings.Contains(pyMid, tok) {
			t.Errorf("expected updated TelescopicStool Blender script to contain %q", tok)
		}
	}

	// Verify RenderingPrecision scaling (Draft vs High)
	root := stager.GetRootLibrary()
	if root != nil {
		root.RenderingPrecision = RenderingPrecisionDraft
		pyDraft := stager.GenerateTelescopicStoolBlenderPy(stoolPlant)
		for _, want := range []string{
			`RENDERING_PRECISION = "Draft"`,
			`RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "800"))`,
			`RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "500"))`,
			`CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "44"))`,
		} {
			if !strings.Contains(pyDraft, want) {
				t.Errorf("Draft TelescopicStool Blender script missing %q", want)
			}
		}

		root.RenderingPrecision = RenderingPrecisionHigh
		pyHigh := stager.GenerateTelescopicStoolBlenderPy(stoolPlant)
		for _, want := range []string{
			`RENDERING_PRECISION = "High"`,
			`RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "2400"))`,
			`RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "1500"))`,
			`CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "352"))`,
		} {
			if !strings.Contains(pyHigh, want) {
				t.Errorf("High TelescopicStool Blender script missing %q", want)
			}
		}
	}

	// Guard checks on nil / non-TelescopicStool plants
	if got := GenerateTelescopicStoolBlenderPy(nil); got != "" {
		t.Errorf("expected empty script for nil plant")
	}
	nonTelescopic := &PlantAbstract{Name: "Other", PlantType: Suspension}
	if got := GenerateTelescopicStoolBlenderPy(nonTelescopic); got != "" {
		t.Errorf("expected empty script for non-TelescopicStool plant")
	}
}

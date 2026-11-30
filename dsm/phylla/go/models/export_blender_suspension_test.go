package models

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTubeVaseSuspensionBlenderPySnapshot(t *testing.T) {
	stage := NewStage("test_suspension_snapshot")

	lib := (&Library{
		Name:              "Herbarium",
		NbPixPerCharacter: 8.0,
	}).Stage(stage)

	plant := (&PlantAbstract{
		Name:               "Tube Vase (2,1,104)",
		PlantType:          TubeVase,
		CurrentView:        VIEW_TUBE_VASE_3D,
		N:                  8,
		M:                  13,
		StackHeight:        20,
		RhombusInsideAngle: 172.0,
		RhombusSideLength:  95.0,
		IsSelected:         true,
	}).Stage(stage)
	lib.Plants = append(lib.Plants, plant)

	vase := (&TubeVaseAbstract{
		Name:                           "Tube Vase (2,1,104)-TubeVaseAbstract",
		RibbonVerticalScale:            1.0,
		RelativeVerticalThickness:      0.01,
		RelativeRadialThickness:        0.04,
		RelativeCuttedStackFloorHeight: 0.0,
		RelativeRotatedTorusSeparation: 0.0,
		RotationRatio:                  1.0,
		RadialRepetitions:              1,
		Transparency:                   0.0,
		ColorCombination:               7,
		VoidLampIntensity:              1.75,
	}).Stage(stage)
	plant.TubeVaseAbstract = vase

	rendered := (&Rendered3DShape{
		Name:    "Plant 1-Rendered3DShape",
		ViewX:   -402.970868,
		ViewY:   145.178596,
		ViewZ:   -165.602479,
		TargetX: 30.760008,
		TargetY: 101.824254,
		TargetZ: 13.792785,
		Fov:     50.0,
	}).Stage(stage)

	diag := (&TubeVase3DDiagram{
		Name:                                      "Plant 1-TubeVase3DDiagram",
		IsChecked:                                 true,
		IsHiddenTorusStackShape:                   true,
		IsHiddenStackOfPartiallyRotatedTorusShape: false,
		Rendered3DShape:                           rendered,
	}).Stage(stage)
	plant.TubeVase3DDiagrams = append(plant.TubeVase3DDiagrams, diag)

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	lamps := ComputeTubeVaseVoidLamps(plant, diag)
	if len(lamps) != 19 {
		t.Fatalf("expected 19 phyllotactic void lamps for StackHeight=20 (N=8, M=13), got %d", len(lamps))
	}

	// Verify geometric invariants on every void lamp and its 3D mesh:
	//  1. Axis crosses the center of the tube (0, YCenter, 0) and points radially outward.
	//  2. External-facing glass vertices sit strictly at r = OuterRadius (collinear with tube exterior).
	//  3. Horizontal cross-sections have exact curvature 1 / OuterRadius matching the tube curvature.
	const nSeg = 24
	const frontVertCount = 1 + 4*nSeg
	for i, vl := range lamps {
		axisNorm := math.Hypot(vl.AxisX, vl.AxisZ)
		if math.Abs(axisNorm-1.0) > 1e-9 || vl.AxisY != 0 {
			t.Fatalf("lamp %d: expected horizontal unit radial axis, got (%.6f, %.6f, %.6f)", i, vl.AxisX, vl.AxisY, vl.AxisZ)
		}

		mesh := BuildTubeVaseVoidLampMesh(vl, nSeg)
		if len(mesh.GlassVerts) < frontVertCount {
			t.Fatalf("lamp %d: expected >= %d glass verts, got %d", i, frontVertCount, len(mesh.GlassVerts))
		}

		// Front center vertex must lie on the ray from tube center (0, YCenter, 0) along (AxisX, 0, AxisZ) at distance OuterRadius
		c0 := mesh.GlassVerts[0]
		dx, dy, dz := c0[0]-0.0, c0[1]-vl.YCenter, c0[2]-0.0
		dotOut := dx*vl.AxisX + dy*vl.AxisY + dz*vl.AxisZ
		crossY := dz*vl.AxisX - dx*vl.AxisZ
		if math.Abs(dotOut-vl.OuterRadius) > 1e-7 || math.Abs(dy) > 1e-7 || math.Abs(crossY) > 1e-7 {
			t.Fatalf("lamp %d: front glass center does not lie on outward radial axis through tube center: dot=%.6f want=%.6f dy=%.6f crossY=%.6f",
				i, dotOut, vl.OuterRadius, dy, crossY)
		}

		// Every vertex on the external-facing glass surface must have horizontal radius == OuterRadius
		// (both collinear with the vertical tube exterior and curving horizontally with curvature 1 / OuterRadius)
		for vi := range frontVertCount {
			v := mesh.GlassVerts[vi]
			rHoriz := math.Hypot(v[0], v[2])
			if math.Abs(rHoriz-vl.OuterRadius) > 1e-7 {
				t.Fatalf("lamp %d front glass vert %d: horizontal radius %.8f != tube OuterRadius %.8f", i, vi, rHoriz, vl.OuterRadius)
			}
		}
	}

	pyScript := GenerateTubeVaseSuspensionBlenderPy(plant)
	if len(pyScript) == 0 {
		t.Fatalf("expected non-empty Blender Python script")
	}

	if strings.Contains(pyScript, "LED_InsideBorder") || strings.Contains(pyScript, "02_Suspension_Inside_LEDs") {
		t.Errorf("expected no ring-border LEDs in generated Blender script ('no more light on the rings')")
	}

	requiredSnippets := []string{
		"01_Pure_Suspension",
		"02_Suspension_Void_Lamps",
		"Suspension_Void_Lamps_Lit",
		"VOID_LAMP_INTENSITY = 1.7500",
		"VOID_LAMPS = [",
		"VoidLamp_Glass_Lit_",
		"VoidLamp_Beam_",
		"BASE_BOTTOM = [",
		"BASE_TOP = [",
		"LAYERS = [",
		"#2b3a4a",
		"#e07a5f",
		"#e9c46a",
		"#457b63",
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(pyScript, snippet) {
			t.Errorf("expected generated Blender script to contain %q", snippet)
		}
	}

	// Verify changing VoidLampIntensity updates the generated parameter
	vase.VoidLampIntensity = 3.25
	pyScriptHigh := GenerateTubeVaseSuspensionBlenderPy(plant)
	if !strings.Contains(pyScriptHigh, "VOID_LAMP_INTENSITY = 3.2500") {
		t.Errorf("expected updated VOID_LAMP_INTENSITY = 3.2500 in generated script")
	}

	outPath := filepath.Join(t.TempDir(), "tube_vase_suspension_blender.py")
	if err := os.WriteFile(outPath, []byte(pyScript), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", outPath, err)
	}
}

func TestGenerateTubeVaseSuspensionBlenderPyFromStage(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_blender_suspension_stage")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}

	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	var targetPlant *PlantAbstract
	for plant := range stage.PlantAbstracts {
		if plant.PlantType == TubeVase {
			targetPlant = plant
			break
		}
	}
	if targetPlant == nil {
		t.Fatalf("expected at least one TubeVase PlantAbstract in stage.go")
	}

	if targetPlant.TubeVaseAbstract.VoidLampIntensity != DefaultTubeVaseVoidLampIntensity {
		t.Errorf("expected default VoidLampIntensity=%.2f after semantic enforcement, got %.2f",
			DefaultTubeVaseVoidLampIntensity, targetPlant.TubeVaseAbstract.VoidLampIntensity)
	}

	pyScript := GenerateTubeVaseSuspensionBlenderPy(targetPlant)
	if len(pyScript) == 0 {
		t.Fatalf("expected non-empty Blender Python script for %q", targetPlant.Name)
	}
	if !strings.Contains(pyScript, "01_Pure_Suspension") || !strings.Contains(pyScript, "02_Suspension_Void_Lamps") {
		t.Errorf("expected both pure and void-lamp scenes in generated script")
	}
	if strings.Contains(pyScript, "LED_InsideBorder") {
		t.Errorf("expected no ring-border LEDs in generated script")
	}
}

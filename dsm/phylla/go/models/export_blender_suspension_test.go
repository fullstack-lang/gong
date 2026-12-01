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

	if math.Abs(vase.VoidLampDiameter-DefaultTubeVaseVoidLampDiameter) > 1e-9 {
		t.Fatalf("expected default VoidLampDiameter=%.2f, got %.4f", DefaultTubeVaseVoidLampDiameter, vase.VoidLampDiameter)
	}

	lamps := ComputeTubeVaseVoidLamps(plant, diag)
	if len(lamps) != 19 {
		t.Fatalf("expected 19 phyllotactic void lamps for StackHeight=20 (N=8, M=13), got %d", len(lamps))
	}

	// Verify geometric invariants on every spherical void lamp and its 3D mesh:
	//  1. Axis crosses the center of the tube (0, YCenter, 0) and points radially outward.
	//  2. SphereDiameter = 2 * SphereRadius > 2 * VoidInscribedRadius (slightly bigger than the void).
	//  3. Sphere center sits inside the suspension (CenterRadius <= InnerRadius) against the rings.
	//  4. Every vertex on the 3D sphere mesh sits at exact distance SphereRadius from (CenterX, CenterY, CenterZ).
	const nSeg = 24
	for i, vl := range lamps {
		axisNorm := math.Hypot(vl.AxisX, vl.AxisZ)
		if math.Abs(axisNorm-1.0) > 1e-9 || vl.AxisY != 0 {
			t.Fatalf("lamp %d: expected horizontal unit radial axis, got (%.6f, %.6f, %.6f)", i, vl.AxisX, vl.AxisY, vl.AxisZ)
		}
		if vl.VoidInscribedRadius <= 0 || vl.SphereRadius <= vl.VoidInscribedRadius {
			t.Fatalf("lamp %d: expected SphereRadius (%.4f) > VoidInscribedRadius (%.4f)",
				i, vl.SphereRadius, vl.VoidInscribedRadius)
		}
		if math.Abs(vl.SphereDiameter-2.0*vl.SphereRadius) > 1e-9 {
			t.Fatalf("lamp %d: SphereDiameter %.6f != 2*SphereRadius %.6f", i, vl.SphereDiameter, 2.0*vl.SphereRadius)
		}
		if vl.CenterRadius > vl.InnerRadius+1e-7 || vl.CenterRadius < 0 {
			t.Fatalf("lamp %d: expected CenterRadius (%.4f) inside InnerRadius (%.4f)",
				i, vl.CenterRadius, vl.InnerRadius)
		}
		if math.Abs(vl.CenterX-vl.CenterRadius*vl.AxisX) > 1e-7 ||
			math.Abs(vl.CenterY-vl.YCenter) > 1e-7 ||
			math.Abs(vl.CenterZ-vl.CenterRadius*vl.AxisZ) > 1e-7 {
			t.Fatalf("lamp %d: unexpected sphere center (%.6f, %.6f, %.6f)", i, vl.CenterX, vl.CenterY, vl.CenterZ)
		}

		mesh := BuildTubeVaseVoidLampMesh(vl, nSeg)
		if len(mesh.GlassVerts) < 50 || len(mesh.GlassFaces) < 50 {
			t.Fatalf("lamp %d: expected spherical UV mesh, got %d verts / %d faces", i, len(mesh.GlassVerts), len(mesh.GlassFaces))
		}
		for vi, v := range mesh.GlassVerts {
			dx := v[0] - vl.CenterX
			dy := v[1] - vl.CenterY
			dz := v[2] - vl.CenterZ
			dist := math.Sqrt(dx*dx + dy*dy + dz*dz)
			if math.Abs(dist-vl.SphereRadius) > 1e-6 {
				t.Fatalf("lamp %d vert %d: radial distance from sphere center %.8f != SphereRadius %.8f",
					i, vi, dist, vl.SphereRadius)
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
		"VOID_LAMP_DIAMETER_RATIO = 1.2200",
		"VOID_LAMPS = [",
		`"sphere_radius_mm":`,
		`"center_r_mm":`,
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

	// Verify changing VoidLampIntensity and VoidLampDiameter updates both the geometry and script parameters
	vase.VoidLampIntensity = 3.25
	vase.VoidLampDiameter = 1.55
	lampsLarger := ComputeTubeVaseVoidLamps(plant, diag)
	for i := range lamps {
		if lampsLarger[i].SphereDiameter <= lamps[i].SphereDiameter {
			t.Fatalf("lamp %d: expected larger SphereDiameter when VoidLampDiameter increases from 1.22 to 1.55 (%.4f vs %.4f)",
				i, lampsLarger[i].SphereDiameter, lamps[i].SphereDiameter)
		}
		if lampsLarger[i].CenterRadius >= lamps[i].CenterRadius {
			t.Fatalf("lamp %d: expected larger sphere resting against inner rings to shift CenterRadius inward (%.4f vs %.4f)",
				i, lampsLarger[i].CenterRadius, lamps[i].CenterRadius)
		}
	}
	pyScriptHigh := GenerateTubeVaseSuspensionBlenderPy(plant)
	if !strings.Contains(pyScriptHigh, "VOID_LAMP_INTENSITY = 3.2500") {
		t.Errorf("expected updated VOID_LAMP_INTENSITY = 3.2500 in generated script")
	}
	if !strings.Contains(pyScriptHigh, "VOID_LAMP_DIAMETER_RATIO = 1.5500") {
		t.Errorf("expected updated VOID_LAMP_DIAMETER_RATIO = 1.5500 in generated script")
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
	if targetPlant.TubeVaseAbstract.VoidLampDiameter != DefaultTubeVaseVoidLampDiameter {
		t.Errorf("expected default VoidLampDiameter=%.2f after semantic enforcement, got %.2f",
			DefaultTubeVaseVoidLampDiameter, targetPlant.TubeVaseAbstract.VoidLampDiameter)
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
	tmpSuspPath := filepath.Join("/tmp", "phylla_tube_vase_suspension_blender.py")
	if err := os.WriteFile(tmpSuspPath, []byte(pyScript), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", tmpSuspPath, err)
	}
}

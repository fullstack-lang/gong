package clock

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
)

func TestGenerateClockMuseumBlenderPyFromStage(t *testing.T) {
	stager, plant := loadSpecimenPlant(t, models.Clock)
	for _, p := range stager.GetStage().GetInstancesSorted[*models.PlantAbstract]() {
		if p != nil && p.PlantType == models.Clock && p.ClockAbstract != nil && p.ClockAbstract.Hour > 0 {
			plant = p
			break
		}
	}
	stager.SetClock3DUpdater(NewClock3DStageUpdater())

	if got := stager.GenerateClockMuseumBlenderPy(nil); got != "" {
		t.Fatalf("expected empty output for nil plant, got %d bytes", len(got))
	}

	pyScript := stager.GenerateClockMuseumBlenderPy(plant)
	if len(pyScript) == 0 {
		t.Fatalf("expected non-empty Clock Museum Blender Python script for %q", plant.Name)
	}

	requiredSnippets := []string{
		"CLOCK_SPAN_M = 0.520000",
		"CLOCK_OUTER_VERTS = [",
		"CLOCK_MINUTES_VERTS = [",
		"CLOCK_HOURS_VERTS = [",
		"Phylla_Clock_Outer_Disc",
		"Phylla_Clock_Minutes_Disc",
		"Phylla_Clock_Hours_Disc",
		"Phylla_Clock_Back_Gold",
		"Phylla_Clock_Minutes_Platinum",
		"Phylla_Clock_Hours_Alabaster",
		"Museum_Chalk_Plaster_Wall",
		"Museum_Limestone_Floor",
		"Reflected_Limestone_Niche",
		"01_Clock_Front_View",
		"02_Clock_Three_Quarter_View",
		"03_Clock_Side_Profile_View",
		"Cam_01_Front_View",
		"Cam_02_Three_Quarter_View",
		"Cam_03_Side_Profile_View",
		"_01_front_view.png",
		"_02_three_quarter_view.png",
		"_03_side_profile_view.png",
	}
	for _, snippet := range requiredSnippets {
		if !strings.Contains(pyScript, snippet) {
			t.Errorf("expected generated Clock Museum Blender script to contain %q", snippet)
		}
	}

	// Ensure non-clock gallery objects are NOT included in the clock-only scene
	forbiddenSnippets := []string{
		"Phylla_Stool_Hero_450mm",
		"Phylla_LowTable_Inner_Top",
		"Phylla_Mirror_Central_Core",
		"Phylla_Gueridon_Black_Ring_",
		"06_Phylla_Tube_Vase_Suspension",
		"build_gallery_sofa",
	}
	for _, forbidden := range forbiddenSnippets {
		if strings.Contains(pyScript, forbidden) {
			t.Errorf("expected clock-only Blender script NOT to contain %q", forbidden)
		}
	}

	tmpOut := filepath.Join("/tmp", "phylla_clock_museum_blender.py")
	if err := os.WriteFile(tmpOut, []byte(pyScript), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", tmpOut, err)
	}
	t.Logf("Generated %s (%d bytes)", tmpOut, len(pyScript))

	// Verify variant with central shaft pin & circular indicator holes (HasCurvedVCutout = false)
	ca := plant.ClockAbstract
	ca.HasCurvedVCutout = false
	ca.ShaftRadius = 4.0
	ca.HourHoleRadius = 0.08
	ca.MinuteHoleRadius = 0.06
	pyWithShaft := stager.GenerateClockMuseumBlenderPy(plant)
	if !strings.Contains(pyWithShaft, "HAS_CURVED_V_CUTOUT = False") {
		t.Errorf("expected HAS_CURVED_V_CUTOUT = False when disabled")
	}
	if strings.Contains(pyWithShaft, "CLOCK_SHAFT_RADIUS_M = 0.000000") {
		t.Errorf("expected positive CLOCK_SHAFT_RADIUS_M when ShaftRadius = 4.0")
	}

	if rootLib := stager.GetRootLibrary(); rootLib != nil {
		rootLib.RenderingPrecision = models.RenderingPrecisionDraft
		pyDraft := stager.GenerateClockMuseumBlenderPy(plant)
		for _, want := range []string{
			`RENDERING_PRECISION = "Draft"`,
			`RENDER_RESOLUTION_X = int(os.environ.get("PHYLLA_RES_X", "800"))`,
			`RENDER_RESOLUTION_Y = int(os.environ.get("PHYLLA_RES_Y", "800"))`,
			`CYCLES_SAMPLES = int(os.environ.get("PHYLLA_SAMPLES", "48"))`,
		} {
			if !strings.Contains(pyDraft, want) {
				t.Errorf("expected Clock Draft Blender script to contain %q", want)
			}
		}
	}
}

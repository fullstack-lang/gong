package models

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func loadFlowerPotForBriefTest(t *testing.T) (*Stager, *PlantAbstract) {
	t.Helper()
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_flower_pot_brief_stage")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	for plant := range stage.PlantAbstracts {
		if plant.Name == "Flower Pot" && plant.PlantType == VaseTrapeze {
			return stager, plant
		}
	}
	t.Fatalf("expected Flower Pot VaseTrapeze PlantAbstract in stage.go")
	return nil, nil
}

func TestFlowerPotBriefGeneratorsAndButtons(t *testing.T) {
	stager, plant := loadFlowerPotForBriefTest(t)

	// 1. Multi-view Blender Python script
	py := GenerateFlowerPotBriefBlenderPy(plant)
	if len(py) == 0 {
		t.Fatalf("expected non-empty brief Blender Python script")
	}
	for _, want := range []string{
		"01_mediterranean_garden.png",
		"02_empty_pot_high_angle.png",
		"03_empty_pot_perspective.png",
		"04_empty_pot_top.png",
		"05_empty_pot_bottom.png",
		"06_empty_nested_shipping.png",
		"SHIPPING_NEST_DY_MM",
		"build_and_render_brief()",
	} {
		if !strings.Contains(py, want) {
			t.Errorf("expected brief Blender script to contain %q", want)
		}
	}

	// 2. 2D Orthographic Technical Drawing Sheet SVG + Specs
	svg2D, specs, ok := GenerateFlowerPot2DTechnicalSheetSVG(plant)
	if !ok || len(svg2D) == 0 {
		t.Fatalf("expected non-empty 2D technical drawing SVG")
	}
	if specs.SinglePotHeightMM <= 100 || specs.OuterRimEqDiamMM <= 100 || specs.WeightKg <= 0.1 {
		t.Errorf("unexpected flower pot specs: %+v", specs)
	}
	for _, want := range []string{
		"01 / PLAN VIEW",
		"02 / SECTION A–A",
		"03 / FRONT ELEVATION",
		"terracottaHatch",
		"mm",
	} {
		if !strings.Contains(svg2D, want) {
			t.Errorf("expected 2D SVG to contain %q", want)
		}
	}

	// 3. HTML editorial brief document
	htmlDoc, _, ok := GenerateFlowerPotBriefHTML(plant, FlowerPotBriefImages{})
	if !ok || len(htmlDoc) == 0 {
		t.Fatalf("expected non-empty brief HTML")
	}
	for _, want := range []string{
		"phylla flower pot",
		"Itamar Burstein",
		"Thomas Peugeot",
		"Half of the plant kingdom grows in spirals",
		"brings botanical geometry back to the garden",
	} {
		if !strings.Contains(htmlDoc, want) {
			t.Errorf("expected brief HTML to contain %q", want)
		}
	}

	// 4. Tree UI buttons (both inline and menu)
	var nodes []*tree.Node
	stager.treePlant(plant, &nodes, plant.CurrentView)
	if len(nodes) == 0 {
		t.Fatalf("expected treePlant to append a plant node")
	}
	var foundInline, foundMenu bool
	for _, btn := range nodes[0].Buttons {
		if btn.Name == "generate Editor Brief (.pdf)" && btn.Icon == string(buttons.BUTTON_picture_as_pdf) {
			foundInline = true
		}
	}
	for _, btn := range nodes[0].Menu.Buttons {
		if btn.Name == "generate Editor Brief (.pdf)" && btn.Icon == string(buttons.BUTTON_picture_as_pdf) {
			foundMenu = true
		}
	}
	if !foundInline {
		t.Errorf("expected inline 'generate Editor Brief (.pdf)' button on Flower Pot node")
	}
	if !foundMenu {
		t.Errorf("expected menu 'generate Editor Brief (.pdf)' button on Flower Pot node")
	}
}

func TestPlasticFlowerPotStageEntryAndBriefGenerators(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_plastic_flower_pot_stage")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	stager := NewStagerForTest(stage)
	stager.enforceSemantic()

	var plasticPot *PlantAbstract
	for plant := range stage.PlantAbstracts {
		if plant.Name == "Plastic Flower Pot" && plant.PlantType == VaseTrapeze {
			plasticPot = plant
			break
		}
	}
	if plasticPot == nil || plasticPot.TubeVaseAbstract == nil {
		t.Fatalf("expected 'Plastic Flower Pot' VaseTrapeze PlantAbstract in stage.go")
	}
	if !plasticPot.TubeVaseAbstract.HasLip || !plasticPot.TubeVaseAbstract.IsSteppedLip {
		t.Fatalf("expected Plastic Flower Pot to have HasLip=true and IsSteppedLip=true")
	}
	if !IsFlowerPotPlanter(plasticPot) {
		t.Fatalf("expected IsFlowerPotPlanter=true for Plastic Flower Pot")
	}

	py := GenerateFlowerPotBriefBlenderPy(plasticPot)
	for _, want := range []string{
		"IS_STEPPED_LIP = True",
		"INNER_STEP_PROFILE = [",
		"create_moulded_plastic_material",
		"SHIPPING_NEST_DY_MM",
	} {
		if !strings.Contains(py, want) {
			t.Errorf("expected plastic pot Blender script to contain %q", want)
		}
	}

	svg2D, specs, ok := GenerateFlowerPot2DTechnicalSheetSVG(plasticPot)
	if !ok || len(svg2D) == 0 {
		t.Fatalf("expected non-empty 2D technical drawing SVG for Plastic Flower Pot")
	}
	if !specs.IsSteppedLip {
		t.Errorf("expected specs.IsSteppedLip=true")
	}
	if specs.LipThickMM != specs.WallThickMM {
		t.Errorf("expected uniform wall & lip thickness on Plastic Flower Pot, got wall=%.2f lip=%.2f",
			specs.WallThickMM, specs.LipThickMM)
	}
	for _, want := range []string{
		"uniform-thickness lip step",
		"Lip step:",
	} {
		if !strings.Contains(svg2D, want) {
			t.Errorf("expected plastic pot 2D SVG to contain %q", want)
		}
	}
	t.Logf("Plastic Flower Pot specs: Ørim=%.1f mm, H=%.1f mm, wall=%.2f mm, step=+%.2f mm, floor=%.2f mm, pitch=%.1f mm, weight=%.2f kg",
		specs.OuterRimEqDiamMM, specs.SinglePotHeightMM, specs.WallThickMM, specs.LipOverhangMM,
		specs.BottomSlabMM, specs.StackPitchDYMM, specs.WeightKg)
}

func TestFlowerPotBriefEndToEndPDF(t *testing.T) {
	if os.Getenv("PHYLLA_RUN_BRIEF_E2E") != "1" {
		t.Skip("set PHYLLA_RUN_BRIEF_E2E=1 to run full headless Blender + Chrome PDF generation")
	}

	_, plant := loadFlowerPotForBriefTest(t)
	blenderBin, err := findBlenderExecutable()
	if err != nil {
		t.Skipf("Blender not available: %v", err)
	}

	outDir := filepath.Join("/tmp", "phylla_flower_pot_brief_e2e")
	_ = os.RemoveAll(outDir)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	py := GenerateFlowerPotBriefBlenderPy(plant)
	pyPath := filepath.Join(outDir, "brief_scene.py")
	if err := os.WriteFile(pyPath, []byte(py), 0o600); err != nil {
		t.Fatalf("write py: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, blenderBin, "--background", "--factory-startup", "--python", pyPath)
	cmd.Dir = outDir
	cmd.Env = append(
		os.Environ(),
		"PHYLLA_OUT_DIR="+outDir,
		"PHYLLA_RES_X=1100",
		"PHYLLA_RES_Y=1100",
		"PHYLLA_SAMPLES=64",
		"PYTHONUNBUFFERED=1",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("headless Blender failed: %v\n%s", err, string(out))
	}

	readImg := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(outDir, name))
		if err != nil || len(b) == 0 {
			t.Fatalf("missing rendered image %s: %v", name, err)
		}
		return b
	}

	imgs := FlowerPotBriefImages{
		GardenHeroPNG:          readImg("01_mediterranean_garden.png"),
		EmptyHighAnglePNG:      readImg("02_empty_pot_high_angle.png"),
		EmptyPerspectivePNG:    readImg("03_empty_pot_perspective.png"),
		EmptyTopPNG:            readImg("04_empty_pot_top.png"),
		EmptyBottomPNG:         readImg("05_empty_pot_bottom.png"),
		EmptyNestedShippingPNG: readImg("06_empty_nested_shipping.png"),
	}

	pdfBytes, err := CompileFlowerPotBriefPDF(ctx, plant, outDir, imgs)
	if err != nil {
		t.Fatalf("CompileFlowerPotBriefPDF failed: %v", err)
	}

	pdfOut := filepath.Join(outDir, "phylla_flower_pot_editor_brief.pdf")
	if err := os.WriteFile(pdfOut, pdfBytes, 0o644); err != nil {
		t.Fatalf("write pdf: %v", err)
	}
	t.Logf("Generated %s (%d bytes)", pdfOut, len(pdfBytes))
}

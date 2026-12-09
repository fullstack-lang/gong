//go:build !wasm

package models

import (
	"bufio"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	markdown_stack "github.com/fullstack-lang/gong/lib/markdown/go/stack"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestScanLinesAndCarriageReturns(t *testing.T) {
	input := "line1\rline2\r\nline3\nline4"
	sc := bufio.NewScanner(strings.NewReader(input))
	sc.Split(scanLinesAndCarriageReturns)
	var got []string
	for sc.Scan() {
		got = append(got, sc.Text())
	}
	want := []string{"line1", "line2", "line3", "line4"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("at %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestHandleBlenderOutputLineAndSavedPNG(t *testing.T) {
	stage := NewStage("test")
	stager := NewStagerForTest(stage)

	sess := stager.ensureRaytraceSession()
	sess.mu.Lock()
	sess.jobCounter = 1
	sess.activeJobID = 1
	sess.status = raytraceStatusRunning
	sess.totalScenes = 2
	sess.startedAt = time.Now()
	sess.mu.Unlock()

	tmpDir := t.TempDir()
	fakePNG := filepath.Join(tmpDir, "out_01.png")
	if err := os.WriteFile(fakePNG, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, 0o600); err != nil {
		t.Fatal(err)
	}

	saved := make(map[string]bool)
	stager.handleBlenderOutputLine(1, "Blender 5.2.3 LTS (hash e13b728c6880)", 2, saved)
	stager.handleBlenderOutputLine(1, "[Phylla Suspension] Built 24 phyllotactic void lamps using Cycles (METAL).", 2, saved)
	stager.handleBlenderOutputLine(1, "[PHYLLA_INIT] scene=01_Pure_Suspension|samples=160|res=1600x1600", 2, saved)
	stager.handleBlenderOutputLine(1, "[PHYLLA_STATS] Remaining: 00:04.20 | Mem: 128M | Sample 80/160", 2, saved)

	sess.mu.Lock()
	if sess.computeDevice != "METAL" {
		t.Fatalf("expected computeDevice METAL, got %q", sess.computeDevice)
	}
	if sess.currentSample != 80 || sess.totalSamples != 160 {
		t.Fatalf("expected 80/160 samples, got %d/%d", sess.currentSample, sess.totalSamples)
	}
	if sess.remainingETA != "00:04.20" || sess.memUsage != "128M" {
		t.Fatalf("unexpected ETA/Mem: %q / %q", sess.remainingETA, sess.memUsage)
	}
	if sess.progressPct <= 10.0 || sess.progressPct >= 60.0 {
		t.Fatalf("unexpected progressPct for scene 1 halfway: %.2f", sess.progressPct)
	}
	sess.mu.Unlock()

	force := stager.handleBlenderOutputLine(1, "[PHYLLA_SAVED] scene=01_Pure_Suspension|path="+fakePNG, 2, saved)
	if !force {
		t.Fatalf("expected forceImmediateUI=true on [PHYLLA_SAVED]")
	}
	sess.mu.Lock()
	if len(sess.images) != 1 || sess.images[0].fileName != "out_01.png" {
		t.Fatalf("expected 1 saved image out_01.png, got %+v", sess.images)
	}
	sess.mu.Unlock()
}

func TestHeadlessBlenderEndToEndSmoke(t *testing.T) {
	if _, err := findBlenderExecutable(); err != nil {
		t.Skipf("Skipping live Blender smoke test: %v", err)
	}

	mux := http.NewServeMux()
	stage := NewStage("test_e2e")
	stager := NewStagerForTest(stage)
	stager.renderMarkdownStage = markdown_stack.NewStack(mux, "testRenderMarkdown", "", "", "", true, true).Stage

	miniPy := `import os, bpy
sc = bpy.context.scene
sc.name = "Smoke_Test_Scene"
sc.render.engine = "CYCLES"
sc.render.resolution_x = 48
sc.render.resolution_y = 48
sc.cycles.samples = 4
sc.cycles.use_denoising = False
out_dir = os.environ.get("PHYLLA_OUT_DIR", "/tmp")
sc.render.filepath = os.path.join(out_dir, "smoke_cycles.png")
print("[Phylla Smoke] Rendering using Cycles (METAL).")
bpy.ops.render.render(write_still=True)
`
	sess := stager.ensureRaytraceSession()
	sess.mu.Lock()
	sess.jobCounter++
	jobID := sess.jobCounter
	sess.activeJobID = jobID
	sess.status = raytraceStatusRunning
	sess.sceneTitle = "Smoke Test"
	sess.totalScenes = 1
	sess.startedAt = time.Now()
	sess.mu.Unlock()

	stager.launchHeadlessBlenderJob(jobID, RaytraceSceneCrystalVase, miniPy, 1)

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		sess.mu.Lock()
		st := sess.status
		sess.mu.Unlock()
		if st != raytraceStatusRunning {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	sess.mu.Lock()
	st := sess.status
	errMsg := sess.errorMessage
	nImgs := len(sess.images)
	sess.mu.Unlock()

	if st != raytraceStatusCompleted {
		t.Fatalf("expected status completed, got %q (err=%q)", st, errMsg)
	}
	if nImgs != 1 {
		t.Fatalf("expected 1 rendered PNG in memory, got %d", nImgs)
	}

	pngSet := *stager.renderMarkdownStage.GetInstancesSet[*markdown.PngImage]()
	if len(pngSet) != 1 {
		t.Fatalf("expected 1 staged markdown.PngImage, got %d", len(pngSet))
	}
}

func TestFlowerPotVsVaseTrapezeInlineRenderButtonAndToolbarLabels(t *testing.T) {
	stagePath := filepath.Join("..", "cmd", "phylla", "data", "stage.go")
	if _, err := os.Stat(stagePath); os.IsNotExist(err) {
		t.Skipf("stage.go not found at %s", stagePath)
	}

	stage := NewStage("test_pot_vs_vase")
	if err := stage.ParseAstFile(stagePath, true); err != nil {
		t.Fatalf("failed to parse stage.go: %v", err)
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	mux := http.NewServeMux()
	stager := NewStagerForTest(stage)
	stager.renderButtonStage = button_stack.NewStack(mux, "testRenderButton", "", "", "", true, true).Stage
	stager.enforceSemantic()

	var vaseTrapeze, flowerPot, mirrorPlant, tablePlant, sofaPlant, telescopicStool *PlantAbstract
	for p := range stage.PlantAbstracts {
		switch p.Name {
		case "Vase Trapeze":
			vaseTrapeze = p
		case "Flower Pot":
			flowerPot = p
		case "Mirror":
			mirrorPlant = p
		case "Table":
			tablePlant = p
		case "Sofa":
			sofaPlant = p
		case "Telescopic stool":
			telescopicStool = p
		}
	}
	if vaseTrapeze == nil || flowerPot == nil || mirrorPlant == nil || tablePlant == nil || sofaPlant == nil || telescopicStool == nil {
		t.Fatalf("expected Vase Trapeze, Flower Pot, Mirror, Table, Sofa, and Telescopic stool in stage.go")
	}

	if IsFlowerPotPlanter(vaseTrapeze) {
		t.Fatalf("expected 'Vase Trapeze' IsFlowerPotPlanter=false")
	}
	if !IsFlowerPotPlanter(flowerPot) {
		t.Fatalf("expected 'Flower Pot' IsFlowerPotPlanter=true")
	}

	assertInlineRenderBtn := func(p *PlantAbstract, expectedBtnName string) {
		var nodes []*tree.Node
		stager.treePlant(p, &nodes, VIEW_PLANT_2D)
		if len(nodes) == 0 || len(nodes[0].Buttons) == 0 {
			t.Fatalf("expected inline buttons on %q node", p.Name)
		}
		if nodes[0].Buttons[0].Name != expectedBtnName {
			t.Fatalf("expected %q inline camera button %q, got %q", p.Name, expectedBtnName, nodes[0].Buttons[0].Name)
		}
	}

	assertInlineRenderBtn(flowerPot, "render Terrace Planter (Cycles)")
	assertInlineRenderBtn(vaseTrapeze, "render Crystal Vase (Cycles)")
	assertInlineRenderBtn(mirrorPlant, "render Mirror Museum (Cycles)")
	assertInlineRenderBtn(tablePlant, "render Salon Low Table (Cycles)")
	assertInlineRenderBtn(sofaPlant, "render Sofa Museum (Cycles)")
	assertInlineRenderBtn(telescopicStool, "render Telescopic Stool (Cycles)")

	for _, p := range []*PlantAbstract{flowerPot, mirrorPlant, tablePlant, sofaPlant, telescopicStool} {
		stager.SetCurrentPlant(p)
		stager.ux_button_render()
		for btn := range stager.renderButtonStage.Buttons {
			if strings.Contains(btn.Label, "headless Blender") {
				t.Fatalf("expected short button Label (not tooltip sentence), got Label=%q", btn.Label)
			}
		}
	}
}

package tests

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	archi_level1 "github.com/fullstack-lang/gong/dsm/archi/go/level1stack"
	archi "github.com/fullstack-lang/gong/dsm/archi/go/models"
	archimate_level1 "github.com/fullstack-lang/gong/dsm/archimate/go/level1stack"
	archimate "github.com/fullstack-lang/gong/dsm/archimate/go/models"
	barrgraph_level1 "github.com/fullstack-lang/gong/dsm/barrgraph/go/level1stack"
	barrgraph "github.com/fullstack-lang/gong/dsm/barrgraph/go/models"
	book_level1 "github.com/fullstack-lang/gong/dsm/book/go/level1stack"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
	capture_level1 "github.com/fullstack-lang/gong/dsm/capture/go/level1stack"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	floss_level1 "github.com/fullstack-lang/gong/dsm/floss/go/level1stack"
	floss "github.com/fullstack-lang/gong/dsm/floss/go/models"
	mmp_level1 "github.com/fullstack-lang/gong/dsm/mmp/go/level1stack"
	mmp "github.com/fullstack-lang/gong/dsm/mmp/go/models"
	phylla_level1 "github.com/fullstack-lang/gong/dsm/phylla/go/level1stack"
	phylla "github.com/fullstack-lang/gong/dsm/phylla/go/models"
	process_level1 "github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	project_level1 "github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	project "github.com/fullstack-lang/gong/dsm/project/go/models"
	req_level1 "github.com/fullstack-lang/gong/dsm/req/go/level1stack"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
	trace_level1 "github.com/fullstack-lang/gong/dsm/req/trace/go/level1stack"
	trace "github.com/fullstack-lang/gong/dsm/req/trace/go/models"
	scenario_level1 "github.com/fullstack-lang/gong/dsm/scenario/go/level1stack"
	scenario "github.com/fullstack-lang/gong/dsm/scenario/go/models"
	statemachines_level1 "github.com/fullstack-lang/gong/dsm/statemachines/go/level1stack"
	statemachines "github.com/fullstack-lang/gong/dsm/statemachines/go/models"
	structure_level1 "github.com/fullstack-lang/gong/dsm/structure/go/level1stack"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
)

func assertSpecificSplitTitle(t *testing.T, dsmName string, splitStage *split.Stage, expectedSubstrings ...string) {
	t.Helper()
	if splitStage == nil {
		t.Fatalf("%s: splitStage is nil", dsmName)
	}
	titles := splitStage.GetInstancesSorted[*split.Title]()
	if len(titles) != 1 {
		t.Fatalf("%s: expected 1 split.Title, got %d", dsmName, len(titles))
	}
	got := strings.TrimSpace(titles[0].Name)
	if got == "" || strings.EqualFold(got, "Ng") {
		t.Fatalf("%s: non-specific tab title %q", dsmName, got)
	}
	for _, want := range expectedSubstrings {
		if !strings.Contains(got, want) {
			t.Errorf("%s: tab title %q missing expected substring %q", dsmName, got, want)
		}
	}
}

func TestAllDSMHaveSpecificTabTitles(t *testing.T) {
	tmp := t.TempDir()

	t.Run("project", func(t *testing.T) {
		p := filepath.Join(tmp, "project_stage.go")
		stack := project_level1.NewLevel1StackDelta("project", "", p, true, true, true)
		stager := project.NewStager(stack.R, stack.Stage, stack.Probe, p)
		assertSpecificSplitTitle(t, "project", stager.GetSplitStage(), "Project", p)
	})

	t.Run("barrgraph", func(t *testing.T) {
		p := filepath.Join(tmp, "barrgraph_stage.go")
		stack := barrgraph_level1.NewLevel1StackDelta("barrgraph", "", p, true, true, true)
		stager := barrgraph.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "barrgraph", stager.GetSplitStage(), "Barrgraph", p)
	})

	t.Run("book", func(t *testing.T) {
		p := filepath.Join(tmp, "book_stage.go")
		stack := book_level1.NewLevel1Stack("book", "", p, true, true)
		stager := book.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "book", stager.GetSplitStage(), "Book", p)
	})

	t.Run("capture", func(t *testing.T) {
		p := filepath.Join(tmp, "capture_stage.go")
		stack := capture_level1.NewLevel1StackDelta("capture", "", p, true, true, true)
		stager := capture.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "capture", stager.GetSplitStage(), "Capture", p)
	})

	t.Run("floss", func(t *testing.T) {
		p := filepath.Join(tmp, "floss_stage.go")
		stack := floss_level1.NewLevel1StackDelta("floss", "", p, true, true, true)
		stager := floss.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "floss", stager.GetSplitStage(), "Floss", p)
	})

	t.Run("phylla", func(t *testing.T) {
		p := filepath.Join(tmp, "phylla_stage.go")
		stack := phylla_level1.NewLevel1StackDelta("phylla", "", p, true, true, true)
		stager := phylla.NewStager(stack.R, stack.Stage, stack.Probe, p, nil, nil, nil, nil)
		assertSpecificSplitTitle(t, "phylla", stager.GetSplitStage(), "Phylla", p)
	})

	t.Run("process", func(t *testing.T) {
		p := filepath.Join(tmp, "process_stage.go")
		stack := process_level1.NewLevel1StackDelta("process", "", p, true, true, true)
		stager := process.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "process", stager.GetSplitStage(), "Process", p)
	})

	t.Run("req", func(t *testing.T) {
		p := filepath.Join(tmp, "req_stage.go")
		stack := req_level1.NewLevel1Stack("req", "", p, true, true)
		stager := req.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "req", stager.GetSplitStage(), "Req", p)
	})

	t.Run("req_trace", func(t *testing.T) {
		p := filepath.Join(tmp, "trace_stage.go")
		stack := trace_level1.NewLevel1Stack("trace", "", p, true, true)
		stager := trace.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "req/trace", stager.GetSplitStage(), "Req Trace", p)
	})

	t.Run("scenario", func(t *testing.T) {
		p := filepath.Join(tmp, "scenario_stage.go")
		stack := scenario_level1.NewLevel1StackDelta("scenario", "", p, true, true, true)
		stager := scenario.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "scenario", stager.GetSplitStage(), "Scenario", p)
	})

	t.Run("statemachines", func(t *testing.T) {
		p := filepath.Join(tmp, "statemachines_stage.go")
		stack := statemachines_level1.NewLevel1StackDelta("statemachines", "", p, true, true, true)
		stager := statemachines.NewStager(stack.R, stack.Stage, stack.Probe, p)
		assertSpecificSplitTitle(t, "statemachines", stager.GetSplitStage(), "State Machines", p)
	})

	t.Run("structure", func(t *testing.T) {
		p := filepath.Join(tmp, "structure_stage.go")
		stack := structure_level1.NewLevel1StackDelta("structure", "", p, true, true, true)
		stager := structure.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "structure", stager.GetSplitStage(), "Structure", p)
	})

	t.Run("archi", func(t *testing.T) {
		p := filepath.Join(tmp, "archi_stage.go")
		stack := archi_level1.NewLevel1Stack("archi", "", p, true, true)
		stager := archi.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "archi", stager.GetSplitStage(), "Archi", p)
	})

	t.Run("archimate", func(t *testing.T) {
		p := filepath.Join(tmp, "archimate_stage.go")
		stack := archimate_level1.NewLevel1Stack("archimate", "", p, true, true, true)
		stager := archimate.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "archimate", stager.GetSplitStage(), "Archimate", p)
	})

	t.Run("mmp", func(t *testing.T) {
		p := filepath.Join(tmp, "mmp_stage.go")
		stack := mmp_level1.NewLevel1Stack("mmp", "", p, true, true)
		stager := mmp.NewStager(stack.R, stack.Stage, stack.Probe)
		assertSpecificSplitTitle(t, "mmp", stager.GetSplitStage(), "MMP", p)
	})

	t.Run("embedded_stagers_omit_tab_title", func(t *testing.T) {
		mux := http.NewServeMux()
		bookStack := book_level1.NewLevel1Stack("emb_book", "", "", true, true)
		capStack := capture_level1.NewLevel1StackDelta("emb_capture", "", "", true, true, true)
		procStack := process_level1.NewLevel1StackDelta("emb_process", "", "", true, true, true)
		structStack := structure_level1.NewLevel1StackDelta("emb_structure", "", "", true, true, true)
		for name, emb := range map[string]*split.Stage{
			"book":      book.NewEmbeddedStager(mux, bookStack.Stage, bookStack.Probe).GetSplitStage(),
			"capture":   capture.NewEmbeddedStager(mux, capStack.Stage, capStack.Probe).GetSplitStage(),
			"process":   process.NewEmbeddedStager(mux, procStack.Stage, procStack.Probe).GetSplitStage(),
			"structure": structure.NewEmbeddedStager(mux, structStack.Stage, structStack.Probe).GetSplitStage(),
		} {
			if got := len(*emb.GetInstancesSet[*split.Title]()); got != 0 {
				t.Errorf("embedded %s staged %d split.Title instances, want 0", name, got)
			}
		}
	})
}

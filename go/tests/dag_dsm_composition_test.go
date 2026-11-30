package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeWorkspaceFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
}

func runCmdInDir(t *testing.T, dir string, envExtra []string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if len(envExtra) > 0 {
		cmd.Env = append(os.Environ(), envExtra...)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command %s %v in %s failed: %v\n%s", name, args, dir, err, string(out))
	}
	return string(out)
}

func TestEndToEndDiamondDSMCompositionAndProbe(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("abs repoRoot: %v", err)
	}

	rootGoModBytes, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		t.Fatalf("read repo go.mod: %v", err)
	}
	rootGoSumBytes, err := os.ReadFile(filepath.Join(repoRoot, "go.sum"))
	if err != nil {
		t.Fatalf("read repo go.sum: %v", err)
	}

	// Extract require blocks from repo go.mod so temp test modules build 100% offline from cache
	modLines := strings.Split(string(rootGoModBytes), "\n")
	var reqLines []string
	for _, line := range modLines {
		if strings.HasPrefix(line, "module ") {
			continue
		}
		reqLines = append(reqLines, line)
	}
	sharedDepsBlock := strings.Join(reqLines, "\n")

	tmp := t.TempDir()

	// Build local gong binary from current workspace source
	gongBin := filepath.Join(tmp, "bin", "gong")
	runCmdInDir(t, repoRoot, nil, "go", "build", "-o", gongBin, "./go/cmd/gong")

	// 1. Create external Go module DSM: github.com/example/extbase
	extBaseDir := filepath.Join(tmp, "extbase")
	extGoMod := "module github.com/example/extbase\n\n" + sharedDepsBlock +
		"\nrequire github.com/fullstack-lang/gong v0.0.0\nreplace github.com/fullstack-lang/gong => " + repoRoot + "\n"

	writeWorkspaceFiles(t, extBaseDir, map[string]string{
		"go.mod": extGoMod,
		"go.sum": string(rootGoSumBytes),
		"go/models/models_abstract.go": `package models

type BaseKind string

const (
	BaseKindPrimary   BaseKind = "PRIMARY"
	BaseKindSecondary BaseKind = "SECONDARY"
)

type BaseUpstreamIF interface {
	GetUpstreamLabel() string
}

// gong:export
type BaseNode struct {
	Name string
	AbstractTypeFields
	Kind BaseKind
	Upstream BaseUpstreamIF
}
`,
	})
	runCmdInDir(t, filepath.Join(extBaseDir, "go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")

	// 2. Create main multi-DSM module with two sibling DSMs (mid1, mid2) and diamond-composing DSM (composite)
	compWsDir := filepath.Join(tmp, "compws")
	compGoMod := "module github.com/example/compws\n\n" + sharedDepsBlock +
		"\nrequire (\n\tgithub.com/fullstack-lang/gong v0.0.0\n\tgithub.com/example/extbase v0.0.0\n)\n" +
		"replace (\n\tgithub.com/fullstack-lang/gong => " + repoRoot + "\n\tgithub.com/example/extbase => ../extbase\n)\n"

	writeWorkspaceFiles(t, compWsDir, map[string]string{
		"go.mod": compGoMod,
		"go.sum": string(rootGoSumBytes),
		"dsm/mid1/go/models/models_abstract.go": `package models

import extbase "github.com/example/extbase/go/models"

// gong:export
type Mid1Item struct {
	Name string
	AbstractTypeFields
	Base *extbase.BaseNode
}
`,
		"dsm/mid2/go/models/models_abstract.go": `package models

import extbase "github.com/example/extbase/go/models"

// gong:export
type Mid2Item struct {
	Name string
	AbstractTypeFields
	Base *extbase.BaseNode
}
`,
		"dsm/composite/go/models/models_abstract.go": `package models

import (
	extbase "github.com/example/extbase/go/models"
	mid1 "github.com/example/compws/dsm/mid1/go/models"
	mid2 "github.com/example/compws/dsm/mid2/go/models"
)

type CompositeAllocation struct {
	Name string
	AbstractTypeFields

	Left      *mid1.Mid1Item
	Rights    []*mid2.Mid2Item
	RootBase  *extbase.BaseNode
	BaseKind  extbase.BaseKind

	//gong:ignore
	TransientFlag bool
}

func (c *CompositeAllocation) GetUpstreamLabel() string {
	return c.Name
}
`,
	})

	// Generate each DSM strictly from its own go/models directory
	runCmdInDir(t, filepath.Join(compWsDir, "dsm/mid1/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")
	runCmdInDir(t, filepath.Join(compWsDir, "dsm/mid2/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")
	runCmdInDir(t, filepath.Join(compWsDir, "dsm/composite/go/models"), nil, gongBin, "generate", "--dsm", "--skipGoModCommands", "--skipGoBuild")

	// 3. Verify WASM compilation of the composed DSM CLI and Probe
	runCmdInDir(t, compWsDir, []string{"GOOS=js", "GOARCH=wasm"}, "go", "build", "./dsm/composite/go/models/probe")

	// 4. Write comprehensive runtime test inside compws verifying diamond DAG behavior, persistence, Clean, and Probe
	writeWorkspaceFiles(t, compWsDir, map[string]string{
		"dsm/composite/go/tests/diamond_runtime_test.go": `package tests

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	extbase "github.com/example/extbase/go/models"
	comp_embed "github.com/example/compws/dsm/composite/go"
	composite "github.com/example/compws/dsm/composite/go/models"
	"github.com/example/compws/dsm/composite/go/models/probe"
	mid1 "github.com/example/compws/dsm/mid1/go/models"
	mid2 "github.com/example/compws/dsm/mid2/go/models"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
)

func TestDiamondDAGStageSharingPersistenceCleanAndProbe(t *testing.T) {
	stage := composite.NewStage("diamond_test")

	// 1. Verify shared Stage instance across diamond paths (composite -> mid1 -> extbase & composite -> mid2 -> extbase)
	if stage.ExtbaseStage == nil || stage.Mid1Stage == nil || stage.Mid2Stage == nil {
		t.Fatal("expected ExtbaseStage, Mid1Stage, and Mid2Stage to be initialized")
	}
	if stage.Mid1Stage.ExtbaseStage != stage.ExtbaseStage {
		t.Fatal("expected Mid1Stage.ExtbaseStage to share stage.ExtbaseStage")
	}
	if stage.Mid2Stage.ExtbaseStage != stage.ExtbaseStage {
		t.Fatal("expected Mid2Stage.ExtbaseStage to share stage.ExtbaseStage")
	}

	// 2. Verify Commit executes once per DAG node (not 3x on diamond leaf ExtbaseStage)
	extCommitCount := 0
	stage.ExtbaseStage.RegisterBeforeCommit(func(*extbase.Stage) {
		extCommitCount++
	})

	// Stage Library in all 4 DSMs (testing same-named GongStruct across all 4 stages)
	_ = (&extbase.Library{Name: "ExtLib"}).Stage(stage.ExtbaseStage)
	_ = (&mid1.Library{Name: "Mid1Lib"}).Stage(stage.Mid1Stage)
	_ = (&mid2.Library{Name: "Mid2Lib"}).Stage(stage.Mid2Stage)
	_ = (&composite.Library{Name: "CompLib1"}).Stage(stage)
	_ = (&composite.Library{Name: "CompLib2"}).Stage(stage)

	b1 := (&extbase.BaseNode{Name: "Core_1", Kind: extbase.BaseKindPrimary}).Stage(stage.ExtbaseStage)
	m1 := (&mid1.Mid1Item{Name: "Left_1", Base: b1}).Stage(stage.Mid1Stage)
	r1 := (&mid2.Mid2Item{Name: "Right_1", Base: b1}).Stage(stage.Mid2Stage)
	r2 := (&mid2.Mid2Item{Name: "Right_2", Base: b1}).Stage(stage.Mid2Stage)
	alloc := (&composite.CompositeAllocation{
		Name:          "Bridge_1",
		Left:          m1,
		Rights:        []*mid2.Mid2Item{r1, r2},
		RootBase:      b1,
		BaseKind:      extbase.BaseKindSecondary,
		TransientFlag: true,
	}).Stage(stage)
	b1.Upstream = alloc

	stage.Commit()
	if extCommitCount != 1 {
		t.Fatalf("expected diamond leaf ExtbaseStage to commit exactly once, got %d", extCommitCount)
	}

	// 3. Single-file marshall & unmarshall round-trip (verifying gong:ignore TransientFlag is excluded)
	codeStr, err := stage.MarshallToString("main")
	if err != nil {
		t.Fatalf("MarshallToString failed: %v", err)
	}
	if strings.Contains(codeStr, "TransientFlag") {
		t.Errorf("expected //gong:ignore TransientFlag to be omitted from marshalled output:\n%s", codeStr)
	}

	restoredSingle := composite.NewStage("restored_single")
	if err := restoredSingle.ParseAstString(codeStr, true); err != nil {
		t.Fatalf("ParseAstString failed: %v", err)
	}
	allocMap := restoredSingle.GetInstancesMapByName[*composite.CompositeAllocation]()
	restAlloc := allocMap["Bridge_1"]
	if restAlloc == nil || restAlloc.Left == nil || restAlloc.Left.Name != "Left_1" {
		t.Fatalf("expected Bridge_1.Left == Left_1 after single-file round-trip")
	}
	if len(restAlloc.Rights) != 2 || restAlloc.Rights[0].Name != "Right_1" || restAlloc.Rights[1].Name != "Right_2" {
		t.Fatalf("expected Bridge_1.Rights == [Right_1, Right_2], got %+v", restAlloc.Rights)
	}
	if restAlloc.Left.Base == nil || restAlloc.Rights[0].Base != restAlloc.Left.Base || restAlloc.RootBase != restAlloc.Left.Base {
		t.Fatalf("expected diamond pointers to converge on the exact same *extbase.BaseNode instance")
	}
	if restAlloc.RootBase.Upstream == nil || restAlloc.RootBase.Upstream.GetUpstreamLabel() != "Bridge_1" {
		t.Fatalf("expected reverse interface RootBase.Upstream to be restored in single-file round-trip, got %v", restAlloc.RootBase.Upstream)
	}
	if restAlloc.BaseKind != extbase.BaseKindSecondary {
		t.Errorf("expected BaseKind == SECONDARY, got %q", restAlloc.BaseKind)
	}

	// 4. Directory persistence round-trip + standalone go build verification (production MarshallFile path)
	dataDir := filepath.Join(t.TempDir(), "composed_data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("MkdirAll dataDir: %v", err)
	}
	stage.MarshallFile(dataDir)

	for _, expectedFile := range []string{"stage_extbase.go", "stage_mid1.go", "stage_mid2.go", "stage_composite.go"} {
		if _, err := os.Stat(filepath.Join(dataDir, expectedFile)); err != nil {
			t.Fatalf("expected per-stage file %s in %s: %v", expectedFile, dataDir, err)
		}
	}

	buildCmd := exec.Command("go", "build", "./...")
	buildCmd.Dir = dataDir
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build ./... in persisted directory failed: %v\n%s", err, string(out))
	}

	restoredDir := composite.NewStage("restored_dir")
	if err := restoredDir.ParseAstFile(dataDir, true); err != nil {
		t.Fatalf("ParseAstFile(dataDir) failed: %v", err)
	}
	if len(restoredDir.GetInstancesMapByName[*composite.Library]()) != 2 ||
		len(restoredDir.ExtbaseStage.GetInstancesMapByName[*extbase.Library]()) != 1 {
		t.Fatalf("expected distinct Library instances preserved per DSM stage")
	}
	dirBaseNode := restoredDir.ExtbaseStage.GetInstancesMapByName[*extbase.BaseNode]()["Core_1"]
	if dirBaseNode == nil || dirBaseNode.Upstream == nil || dirBaseNode.Upstream.GetUpstreamLabel() != "Bridge_1" {
		t.Fatalf("expected reverse interface Core_1.Upstream == Bridge_1 after directory round-trip, got %v", dirBaseNode)
	}

	// 5. Verify StageSet Probe: tree, non-clobbered ComputeInstancesNb, form, and cross-stage slice editing
	mux := http.NewServeMux()
	p := probe.NewProbe(mux, comp_embed.GoModelsDir, comp_embed.GoDiagramsDir, true, stage)
	counts := p.ComputeInstancesNb()
	if counts["Library"] != 2 || counts["models.Library"] != 2 || counts["extbase.Library"] != 1 || counts["mid1.Library"] != 1 {
		t.Fatalf("unexpected ComputeInstancesNb counts across same-named Library structs: %+v", counts)
	}

	// Edit cross-stage slice Rights via Probe form (keep only Right_2)
	probe.FillUpFormFromGongstruct(alloc, p)
	var fg *form.FormGroup
	for g := range p.GetFormStage().FormGroups {
		fg = g
		break
	}
	if fg == nil {
		t.Fatal("expected FormGroup for CompositeAllocation")
	}
	foundSliceBtn := false
	for _, div := range fg.FormDivs {
		if div.Name == "Rights" && div.FormEditAssocButton != nil {
			foundSliceBtn = true
			div.FormEditAssocButton.AssociationStorage = "[1]"
		}
	}
	if !foundSliceBtn {
		t.Fatal("expected editable FormEditAssocButton for cross-stage slice Rights")
	}
	p.GetFormStage().Commit()
	fg.OnSave.OnSave()
	if len(alloc.Rights) != 1 || alloc.Rights[0] != r2 {
		t.Fatalf("expected Probe save to update cross-stage slice Rights to [Right_2], got %+v", alloc.Rights)
	}

	// 6. Verify cross-stage Clean() nils dangling pointers across the DAG when upstream instances are unstaged
	b1.Unstage(stage.ExtbaseStage)
	r2.Unstage(stage.Mid2Stage)
	if !stage.Clean() {
		t.Fatal("expected stage.Clean() to report modifications after unstaging cross-stage targets")
	}
	if alloc.RootBase != nil {
		t.Errorf("expected alloc.RootBase to be nilled by cross-stage Clean()")
	}
	if len(alloc.Rights) != 0 {
		t.Errorf("expected alloc.Rights to be cleaned to empty slice, got %+v", alloc.Rights)
	}
	if m1.Base != nil {
		t.Errorf("expected m1.Base in Mid1Stage to be nilled by Clean()")
	}
}
`,
	})

	runCmdInDir(t, compWsDir, nil, "go", "test", "-v", "./dsm/composite/go/tests/...")
}

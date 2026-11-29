package models

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFiles(t *testing.T, base string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
}

func TestDAGComposition_StandaloneDSMsExcludeGongFrameworkLibs(t *testing.T) {
	dsmDirs := []string{
		"../../dsm/barrgraph/go/models",
		"../../dsm/process/go/models",
		"../../dsm/structure/go/models",
		"../../dsm/project/go/models",
	}
	for _, dir := range dsmDirs {
		stage := NewStage("")
		mPkg, err := LoadSource(stage, dir)
		if err != nil {
			t.Fatalf("LoadSource(%s) failed: %v", dir, err)
		}
		if mPkg.StageSet == nil {
			t.Fatalf("expected StageSet for %s", dir)
		}
		if len(mPkg.StageSet.Fields) != 1 || !mPkg.StageSet.Fields[0].IsLocal {
			t.Errorf("expected standalone DSM %s to have only 1 local StageSet field (excluding lib/svg, lib/form, lib/tree), got %d fields: %+v",
				dir, len(mPkg.StageSet.Fields), mPkg.StageSet.Fields)
		}
	}
}

func TestDAGComposition_ComposingRealSiblingDSMsViaReplace(t *testing.T) {
	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("abs repoRoot: %v", err)
	}

	tmp := t.TempDir()
	writeTestFiles(t, tmp, map[string]string{
		"go.mod": "module github.com/example/pilot_mdsm\n\ngo 1.24\n\nrequire github.com/fullstack-lang/gong v0.0.0\nreplace github.com/fullstack-lang/gong => " + repoRoot + "\n",
		"dsm/weaving/go/models/docs.go": "// generated code - do not edit\npackage models\n",
		"dsm/weaving/go/models/models.go": `package models

import (
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
)

type ResourceAllocation struct {
	Name string

	Part      *structure.Part
	Resources []*process.Resource

	// non-exported framework field must not pull lib/svg into StageSet
	rect *svg.Rect
}
`,
	})

	weavingModelsDir := filepath.Join(tmp, "dsm/weaving/go/models")
	stage := NewStage("")
	mPkg, err := LoadSource(stage, weavingModelsDir)
	if err != nil {
		t.Fatalf("LoadSource failed: %v", err)
	}
	if mPkg.StageSet == nil {
		t.Fatal("expected synthesized StageSet")
	}

	if len(mPkg.StageSet.Fields) != 3 {
		t.Fatalf("expected 3 StageSet fields (Stage, StructureStage, ProcessStage), got %d", len(mPkg.StageSet.Fields))
	}

	byAlias := make(map[string]*StageSetField)
	for _, f := range mPkg.StageSet.Fields {
		byAlias[f.ImportAlias] = f
	}

	if f := byAlias["models"]; f == nil || !f.IsLocal || f.Name != "Stage" {
		t.Errorf("unexpected local field: %+v", f)
	}
	if f := byAlias["process"]; f == nil || f.IsLocal || f.Name != "ProcessStage" || f.PackageName != "models" {
		t.Errorf("expected ProcessStage (alias 'process', package 'models'), got %+v", f)
	}
	if f := byAlias["structure"]; f == nil || f.IsLocal || f.Name != "StructureStage" || f.PackageName != "models" {
		t.Errorf("expected StructureStage (alias 'structure', package 'models'), got %+v", f)
	}

	// Verify go/types resolved cross-module *structure.Part and []*process.Resource
	if mPkg.TypesPkg == nil {
		t.Fatal("expected non-nil TypesPkg")
	}
	allocObj := mPkg.TypesPkg.Scope().Lookup("ResourceAllocation")
	if allocObj == nil {
		t.Fatal("expected ResourceAllocation in TypesPkg scope")
	}
	if strings.Contains(allocObj.Type().Underlying().String(), "invalid type") {
		t.Errorf("expected resolved field types on ResourceAllocation, got: %s", allocObj.Type().Underlying().String())
	}
}

func TestDAGComposition_DiamondAcrossModCacheReplaceSiblingAndGoWork(t *testing.T) {
	tmp := t.TempDir()
	fakeModCache := filepath.Join(tmp, "gomodcache")
	t.Setenv("GOMODCACHE", fakeModCache)

	// 1. Leaf DSM in GOMODCACHE: github.com/example/core-dsm@v0.1.0/go/models
	coreModDir := filepath.Join(fakeModCache, "github.com", "example", "core-dsm@v0.1.0")
	writeTestFiles(t, coreModDir, map[string]string{
		"go.mod":                 "module github.com/example/core-dsm\n\ngo 1.24\n",
		"go/models/docs.go":      "// generated code - do not edit\n// Default generated models package docs\npackage models\n",
		"go/models/zzz_gong.go":  "// generated code - do not edit\npackage models\ntype Stage struct{}\n",
		"go/models/core_item.go": "package models\n\ntype CoreIF interface {\n\tGetCoreTag() string\n}\n\ntype CoreItem struct {\n\tName string\n}\n",
	})

	// 2. External DSM via local replace: ../left_dsm -> github.com/example/left-dsm
	leftModDir := filepath.Join(tmp, "left_dsm")
	writeTestFiles(t, leftModDir, map[string]string{
		"go.mod": "module github.com/example/left-dsm\n\ngo 1.24\n\nrequire github.com/example/core-dsm v0.1.0\n",
		"go/models/docs.go": "// generated code - do not edit\npackage models\n",
		"go/models/left.go": `package models

import core "github.com/example/core-dsm/go/models"

type LeftNode struct {
	Name string
	Core *core.CoreItem
}
`,
	})

	// 3. Main workspace module with sibling DSM (dsm/right) and composing root DSM (dsm/top)
	mainModDir := filepath.Join(tmp, "main_ws")
	writeTestFiles(t, mainModDir, map[string]string{
		"go.mod": `module github.com/example/main-ws

go 1.24

require (
	github.com/example/core-dsm v0.1.0
	github.com/example/left-dsm v0.0.0
)

replace github.com/example/left-dsm => ../left_dsm
`,
		"dsm/right/go/models/docs.go": "// generated code - do not edit\npackage models\n",
		"dsm/right/go/models/right.go": `package models

import core "github.com/example/core-dsm/go/models"

type RightNode struct {
	Name string
	Core *core.CoreItem
}
`,
		"dsm/top/go/models/docs.go": "// generated code - do not edit\npackage models\n",
		"dsm/top/go/models/top.go": `package models

import (
	core "github.com/example/core-dsm/go/models"
	left "github.com/example/left-dsm/go/models"
	right "github.com/example/main-ws/dsm/right/go/models"
)

type TopBridge struct {
	Name  string
	Left  *left.LeftNode
	Right *right.RightNode
	Core  *core.CoreItem
}

func (*TopBridge) GetCoreTag() string { return "bridge" }
`,
	})

	topDir := filepath.Join(mainModDir, "dsm/top/go/models")
	deps, err := DiscoverModelDependenciesWithInfo(topDir)
	if err != nil {
		t.Fatalf("DiscoverModelDependenciesWithInfo failed: %v", err)
	}
	if len(deps) != 3 {
		t.Fatalf("expected 3 unique DAG dependencies (core, left, right), got %d: %+v", len(deps), deps)
	}

	// Topological check: core-dsm must appear strictly before both left-dsm and right
	idxByPath := make(map[string]int)
	for i, d := range deps {
		idxByPath[d.ImportPath] = i
	}
	coreIdx, okCore := idxByPath["github.com/example/core-dsm/go/models"]
	leftIdx, okLeft := idxByPath["github.com/example/left-dsm/go/models"]
	rightIdx, okRight := idxByPath["github.com/example/main-ws/dsm/right/go/models"]
	if !okCore || !okLeft || !okRight {
		t.Fatalf("missing expected DAG import paths: %+v", idxByPath)
	}
	if coreIdx >= leftIdx || coreIdx >= rightIdx {
		t.Errorf("expected core-dsm (idx %d) before left-dsm (idx %d) and right (idx %d)", coreIdx, leftIdx, rightIdx)
	}

	stage := NewStage("")
	topPkg, err := LoadSource(stage, topDir)
	if err != nil {
		t.Fatalf("LoadSource(topDir) failed: %v", err)
	}
	if topPkg.StageSet == nil || len(topPkg.StageSet.Fields) != 4 {
		t.Fatalf("expected 4 StageSet fields on topPkg, got: %+v", topPkg.StageSet)
	}
	if !topPkg.Implements("TopBridge", "core.CoreIF") {
		t.Errorf("expected TopBridge to satisfy imported GOMODCACHE interface core.CoreIF")
	}

	// 4. Verify go.work workspace resolution as well
	workRoot := filepath.Join(tmp, "work_test")
	writeTestFiles(t, workRoot, map[string]string{
		"go.work":                "go 1.24\n\nuse (\n\t./mod_upstream\n\t./mod_downstream\n)\n",
		"mod_upstream/go.mod":    "module github.com/example/up\n\ngo 1.24\n",
		"mod_upstream/docs.go":   "// generated code - do not edit\npackage up\n",
		"mod_upstream/models.go": "package up\n\ntype UpEntity struct {\n\tName string\n}\n",
		"mod_downstream/go.mod":  "module github.com/example/down\n\ngo 1.24\n",
		"mod_downstream/go/models/docs.go": "// generated code - do not edit\npackage models\n",
		"mod_downstream/go/models/models.go": `package models

import "github.com/example/up"

type DownEntity struct {
	Name string
	Up   *up.UpEntity
}
`,
	})
	workDeps, err := DiscoverModelDependenciesWithInfo(filepath.Join(workRoot, "mod_downstream/go/models"))
	if err != nil {
		t.Fatalf("go.work DiscoverModelDependenciesWithInfo failed: %v", err)
	}
	if len(workDeps) != 1 || workDeps[0].ImportPath != "github.com/example/up" {
		t.Fatalf("expected [github.com/example/up] from go.work, got: %+v", workDeps)
	}
}

func TestDAGComposition_EnforcesAcyclicity(t *testing.T) {
	t.Run("DirectSiblingCycle", func(t *testing.T) {
		tmp := t.TempDir()
		writeTestFiles(t, tmp, map[string]string{
			"go.mod":                "module github.com/example/cyc\n\ngo 1.24\n",
			"dsm/a/go/models/docs.go": "package models\n",
			"dsm/a/go/models/a.go": `package models

import b "github.com/example/cyc/dsm/b/go/models"

type A struct {
	Name string
	B    *b.B
}
`,
			"dsm/b/go/models/docs.go": "package models\n",
			"dsm/b/go/models/b.go": `package models

import a "github.com/example/cyc/dsm/a/go/models"

type B struct {
	Name string
	A    *a.A
}
`,
		})

		aDir := filepath.Join(tmp, "dsm/a/go/models")
		_, err := DiscoverModelDependencies(aDir)
		if err == nil || !strings.Contains(err.Error(), "import cycle") {
			t.Fatalf("expected import cycle error from DiscoverModelDependencies, got: %v", err)
		}

		stage := NewStage("")
		_, errLoad := LoadSource(stage, aDir)
		if errLoad == nil || !strings.Contains(errLoad.Error(), "import cycle") {
			t.Fatalf("expected import cycle error from LoadSource, got: %v", errLoad)
		}
	})

	t.Run("ThreeNodeCrossModuleCycle", func(t *testing.T) {
		tmp := t.TempDir()
		writeTestFiles(t, tmp, map[string]string{
			"mod_a/go.mod": "module github.com/example/moda\n\ngo 1.24\n\nrequire github.com/example/modb v0.0.0\nreplace github.com/example/modb => ../mod_b\nreplace github.com/example/modc => ../mod_c\n",
			"mod_a/go/models/docs.go": "package models\n",
			"mod_a/go/models/a.go": `package models

import b "github.com/example/modb/go/models"

type A struct {
	Name string
	B    *b.B
}
`,
			"mod_b/go.mod": "module github.com/example/modb\n\ngo 1.24\n\nrequire github.com/example/modc v0.0.0\n",
			"mod_b/go/models/docs.go": "package models\n",
			"mod_b/go/models/b.go": `package models

import c "github.com/example/modc/go/models"

type B struct {
	Name string
	C    *c.C
}
`,
			"mod_c/go.mod": "module github.com/example/modc\n\ngo 1.24\n\nrequire github.com/example/moda v0.0.0\nreplace github.com/example/moda => ../mod_a\n",
			"mod_c/go/models/docs.go": "package models\n",
			"mod_c/go/models/c.go": `package models

import a "github.com/example/moda/go/models"

type C struct {
	Name string
	A    *a.A
}
`,
		})

		_, err := DiscoverModelDependencies(filepath.Join(tmp, "mod_a/go/models"))
		if err == nil || !strings.Contains(err.Error(), "import cycle") {
			t.Fatalf("expected cross-module import cycle error, got: %v", err)
		}
	})
}

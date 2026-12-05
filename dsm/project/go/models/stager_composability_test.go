package models

import (
	"net/http"
	"strings"
	"testing"

	button_controllers "github.com/fullstack-lang/gong/lib/button/go/controllers"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_controllers "github.com/fullstack-lang/gong/lib/form/go/controllers"
	load_controllers "github.com/fullstack-lang/gong/lib/load/go/controllers"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_controllers "github.com/fullstack-lang/gong/lib/split/go/controllers"
	svg_controllers "github.com/fullstack-lang/gong/lib/svg/go/controllers"
	tree_controllers "github.com/fullstack-lang/gong/lib/tree/go/controllers"
)

func collectEmbeddedAreaStackNames(area *split.AsSplitArea, trees, svgs, forms, loads, buttons *[]string) {
	if area == nil {
		return
	}
	if area.Tree != nil {
		*trees = append(*trees, area.Tree.StackName)
	}
	if area.Svg != nil {
		*svgs = append(*svgs, area.Svg.StackName)
	}
	if area.Form != nil {
		*forms = append(*forms, area.Form.StackName)
	}
	if area.Load != nil {
		*loads = append(*loads, area.Load.StackName)
	}
	if area.Button != nil {
		*buttons = append(*buttons, area.Button.StackName)
	}
	if area.AsSplit != nil {
		for _, child := range area.AsSplit.AsSplitAreas {
			collectEmbeddedAreaStackNames(child, trees, svgs, forms, loads, buttons)
		}
	}
}

func TestStagerSubStackNamespacingAndComposableSplitViews(t *testing.T) {
	mux := http.NewServeMux()

	rootStage := NewStage("root_dsm")
	rootProbe := &stubProbe{formStage: form.NewStage("root_dsm-form")}
	rootStager := NewStager(mux, rootStage, rootProbe, "data/stage.go")

	rootBackRepoBefore := split_controllers.GetController().Map_BackRepos[""]
	if rootBackRepoBefore == nil {
		t.Fatal("expected root Stager to register splitStage under empty root key \"\"")
	}

	childStage := NewStage("child_dsm")
	childProbe := &stubProbe{formStage: form.NewStage("child_dsm-form")}
	childStager := NewEmbeddedStager(mux, childStage, childProbe)

	// 1. Embedded Stager must NOT clobber the root "" splitStage
	if rootStager.GetSplitStage().GetName() != "" {
		t.Fatalf("root splitStage name = %q, want \"\"", rootStager.GetSplitStage().GetName())
	}
	if childStager.GetSplitStage().GetName() != "child_dsm-split" {
		t.Fatalf("child splitStage name = %q, want \"child_dsm-split\"", childStager.GetSplitStage().GetName())
	}
	if split_controllers.GetController().Map_BackRepos[""] != rootBackRepoBefore {
		t.Fatal("NewEmbeddedStager overwrote root Map_BackRepos[\"\"] split instance")
	}
	if split_controllers.GetController().Map_BackRepos["child_dsm-split"] == nil {
		t.Fatal("expected child_dsm-split in split Map_BackRepos")
	}
	rootTitles := rootStager.GetSplitStage().GetInstancesSorted[*split.Title]()
	if len(rootTitles) != 1 || rootTitles[0].Name == "" || rootTitles[0].Name == "Ng" || !strings.Contains(rootTitles[0].Name, "Project") {
		t.Fatalf("expected standalone Project Stager to stage a specific split.Title, got %+v", rootTitles)
	}
	if len(*childStager.GetSplitStage().GetInstancesSet[*split.Title]()) != 0 {
		t.Fatal("expected embedded Stager not to stage a browser tab split.Title")
	}

	// 2. All UI sub-stacks must be namespaced with stage.GetName() and coexist in controller registries
	if got := rootStager.GetTreeStage().GetName(); got != "root_dsm-tree" {
		t.Errorf("root treeStage name = %q, want root_dsm-tree", got)
	}
	if got := childStager.GetTreeStage().GetName(); got != "child_dsm-tree" {
		t.Errorf("child treeStage name = %q, want child_dsm-tree", got)
	}
	if tree_controllers.GetController().Map_BackRepos["root_dsm-tree"] == nil ||
		tree_controllers.GetController().Map_BackRepos["child_dsm-tree"] == nil {
		t.Fatal("expected both root_dsm-tree and child_dsm-tree in tree controller Map_BackRepos")
	}
	if tree_controllers.GetController().Map_BackRepos["root_dsm-tree"] == tree_controllers.GetController().Map_BackRepos["child_dsm-tree"] {
		t.Fatal("root and child treeStage share the same BackRepo")
	}

	if svg_controllers.GetController().Map_BackRepos["root_dsm-svg"] == nil ||
		svg_controllers.GetController().Map_BackRepos["child_dsm-svg"] == nil {
		t.Fatal("expected both root_dsm-svg and child_dsm-svg in svg controller Map_BackRepos")
	}
	if form_controllers.GetController().Map_BackRepos["root_dsm-shapeFormStage"] == nil ||
		form_controllers.GetController().Map_BackRepos["child_dsm-shapeFormStage"] == nil {
		t.Fatal("expected both root_dsm-shapeFormStage and child_dsm-shapeFormStage in form controller Map_BackRepos")
	}
	if button_controllers.GetController().Map_BackRepos["root_dsm-button"] == nil ||
		button_controllers.GetController().Map_BackRepos["child_dsm-button"] == nil {
		t.Fatal("expected both root_dsm-button and child_dsm-button in button controller Map_BackRepos")
	}
	if load_controllers.GetController().Map_BackRepos["root_dsm-load"] == nil ||
		load_controllers.GetController().Map_BackRepos["child_dsm-load"] == nil {
		t.Fatal("expected both root_dsm-load and child_dsm-load in load controller Map_BackRepos")
	}

	// 3. Verify BuildMainEditSplitArea() on root (includes Load/Button) vs embedded (omits duplicate Load/Button)
	var rootTrees, rootSvgs, rootForms, rootLoads, rootButtons []string
	collectEmbeddedAreaStackNames(rootStager.BuildMainEditSplitArea(), &rootTrees, &rootSvgs, &rootForms, &rootLoads, &rootButtons)
	if len(rootLoads) != 1 || len(rootButtons) != 1 {
		t.Fatalf("expected standalone BuildMainEditSplitArea to include 1 Load and 1 Button, got loads=%v buttons=%v", rootLoads, rootButtons)
	}

	childAreaTab := childStager.BuildMainEditSplitArea()
	var childTrees, childSvgs, childForms, childLoads, childButtons []string
	collectEmbeddedAreaStackNames(childAreaTab, &childTrees, &childSvgs, &childForms, &childLoads, &childButtons)
	if len(childLoads) != 0 || len(childButtons) != 0 {
		t.Fatalf("expected embedded BuildMainEditSplitArea to omit duplicate Load/Button bars, got loads=%v buttons=%v", childLoads, childButtons)
	}
	if len(childTrees) != 1 || childTrees[0] != "child_dsm-tree" {
		t.Errorf("unexpected child tree stacks: %v", childTrees)
	}
	if len(childSvgs) != 1 || childSvgs[0] != "child_dsm-svg" {
		t.Errorf("unexpected child svg stacks: %v", childSvgs)
	}
	if len(childForms) != 2 || !strings.Contains(strings.Join(childForms, ","), "child_dsm-form") || !strings.Contains(strings.Join(childForms, ","), "child_dsm-shapeFormStage") {
		t.Errorf("unexpected child form stacks: %v", childForms)
	}

	// 4. Verify staging embedded views into both a dedicated perspective tab and a side-by-side workbench View
	childAreaWorkbench := childStager.BuildMainEditSplitArea()
	if childAreaWorkbench == childAreaTab {
		t.Fatal("expected BuildMainEditSplitArea() to return a fresh *split.AsSplitArea on each call")
	}
	childAreaWorkbench.IsAny = false
	childAreaWorkbench.Size = 50

	rootAreaWorkbench := rootStager.BuildMainEditSplitArea()
	rootAreaWorkbench.IsAny = false
	rootAreaWorkbench.Size = 50

	rootStager.GetSplitStage().StageBranch(&split.View{
		Name:      "Child Perspective",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			childAreaTab,
		},
	})
	rootStager.GetSplitStage().StageBranch(&split.View{
		Name:      "Side-by-Side Workbench",
		Direction: split.Horizontal,
		RootAsSplitAreas: []*split.AsSplitArea{
			rootAreaWorkbench,
			childAreaWorkbench,
		},
	})
	rootStager.GetSplitStage().Commit()

	if !rootStager.GetSplitStage().IsStaged(childAreaTab) || !rootStager.GetSplitStage().IsStaged(childAreaWorkbench) {
		t.Fatal("expected both perspective and workbench embedded AsSplitAreas to be staged cleanly in root splitStage")
	}
}

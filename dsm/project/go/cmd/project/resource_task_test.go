package main

import (
	"path/filepath"
	"testing"

	"github.com/fullstack-lang/gong/dsm/project/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/project/go/models"
	svg_models "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree_models "github.com/fullstack-lang/gong/lib/tree/go/models"
)

func TestResourceTaskRACIAndContribution(t *testing.T) {
	stack := level1stack.NewLevel1StackDelta("test_resource_task_raci", "", "", true, false, false)
	stager := models.NewStager(
		stack.R,
		stack.Stage,
		stack.Probe,
		"",
	)
	stage := stack.Stage

	lib := stager.GetRootLibrary()
	lib.Name = "RootLib"
	lib.IsExpanded = true

	for d := range *stage.GetInstancesSet[*models.Diagram]() {
		d.IsChecked = false
	}

	john := (&models.Resource{Name: "John"}).Stage(stage)
	lib.RootResources = []*models.Resource{john}

	task := (&models.Task{Name: "Design API"}).Stage(stage)
	lib.RootTasks = []*models.Task{task}

	// Stage ResourceTask as orphan first to verify orphan reattachment + default naming
	rt := (&models.ResourceTask{
		Resource:               john,
		Task:                   task,
		RACI:                   models.RACI_RESPONSIBLE,
		ContributionPercentage: 20,
	}).Stage(stage)

	// Stage a duplicate ResourceTask for the same (Resource, Task) pair to verify deduplication
	dupRT := (&models.ResourceTask{
		Resource:               john,
		Task:                   task,
		RACI:                   models.RACI_INFORMED,
		ContributionPercentage: 5,
	}).Stage(stage)
	_ = dupRT

	diag := (&models.Diagram{
		Name:                    "AllocationDiagram",
		IsChecked:               true,
		IsEditable_:             true,
		IsExpanded:              true,
		IsResourcesNodeExpanded: true,
		IsWBSNodeExpanded:       true,
		ResourcesWhoseNodeIsExpanded: []*models.Resource{
			john,
		},
		ResourcesWhoseTaskNodeIsExpanded: []*models.Resource{
			john,
		},
		TasksWhoseNodeIsExpanded: []*models.Task{
			task,
		},
		TasksWhoseResourceNodeIsExpanded: []*models.Task{
			task,
		},
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag)

	resShape := (&models.ResourceShape{
		Name:     "AllocationDiagram-John",
		Resource: john,
		RectShape: models.RectShape{
			X: 50, Y: 50, Width: 220, Height: 70,
		},
	}).Stage(stage)
	diag.Resource_Shapes = []*models.ResourceShape{resShape}

	taskShape := (&models.TaskShape{
		Name: "AllocationDiagram-Design API",
		Task: task,
		RectShape: models.RectShape{
			X: 400, Y: 50, Width: 220, Height: 70,
		},
	}).Stage(stage)
	diag.Task_Shapes = []*models.TaskShape{taskShape}

	rtShape := (&models.ResourceTaskShape{
		Name:         "AllocationDiagram-John-Design API",
		ResourceTask: rt,
	}).Stage(stage)
	diag.ResourceTaskShapes = []*models.ResourceTaskShape{rtShape}

	stage.Commit()

	// 1. Verify deduplication and orphan reattachment to Library.ResourceTasks
	allRTs := stage.GetInstancesSorted[*models.ResourceTask]()
	if len(allRTs) != 1 {
		t.Fatalf("expected 1 ResourceTask after deduplication, got %d", len(allRTs))
	}
	if len(lib.ResourceTasks) != 1 || lib.ResourceTasks[0] != rt {
		t.Fatalf("expected rt to be reattached to lib.ResourceTasks, got %v", lib.ResourceTasks)
	}
	if rt.Name != "John -> Design API" {
		t.Errorf("expected rt.Name = %q, got %q", "John -> Design API", rt.Name)
	}

	// 2. Verify SVG link rendering with "R - 20%" label
	svgObj := stager.GetSvgObject()
	if svgObj == nil {
		t.Fatal("expected non-nil svgObject")
	}
	var foundLink *svg_models.Link
	for _, layer := range svgObj.Layers {
		for _, l := range layer.Links {
			if l.Start != nil && l.End != nil && l.Start.Name == "John" && l.End.Name == "Design API" {
				foundLink = l
			}
		}
	}
	if foundLink == nil {
		t.Fatal("expected SVG link from John to Design API")
	}
	if len(foundLink.TextAtArrowStart) != 1 || foundLink.TextAtArrowStart[0].Content != "R - 20%" {
		t.Fatalf("expected link label 'R - 20%%', got %+v", foundLink.TextAtArrowStart)
	}

	// 3. Verify Tree nodes under Resource and Task
	treeStage := stager.GetTreeStage()
	foundTaskUnderResource := false
	foundResourceUnderTask := false
	for node := range *treeStage.GetInstancesSet[*tree_models.Node]() {
		if node.Name == "Design API [R - 20%]" {
			foundTaskUnderResource = true
		}
		if node.Name == "John [R - 20%]" {
			foundResourceUnderTask = true
		}
	}
	if !foundTaskUnderResource {
		t.Errorf("expected 'Design API [R - 20%%]' node under Resource in tree")
	}
	if !foundResourceUnderTask {
		t.Errorf("expected 'John [R - 20%%]' node under Task in tree")
	}

	// 4. Verify renaming Resource updates ResourceTask.Name automatically
	john.Name = "John Doe"
	stage.Commit()
	if rt.Name != "John Doe -> Design API" {
		t.Errorf("expected rt.Name = %q after rename, got %q", "John Doe -> Design API", rt.Name)
	}

	// 5. Verify plain association (RACI_NONE, 0%) renders link without text label
	rt.RACI = models.RACI_NONE
	rt.ContributionPercentage = 0
	stage.Commit()
	svgObjPlain := stager.GetSvgObject()
	var plainLink *svg_models.Link
	for _, layer := range svgObjPlain.Layers {
		for _, l := range layer.Links {
			if l.Start != nil && l.End != nil && l.Start.Name == "John Doe" && l.End.Name == "Design API" {
				plainLink = l
			}
		}
	}
	if plainLink == nil {
		t.Fatal("expected plain SVG link from John Doe to Design API")
	}
	if len(plainLink.TextAtArrowStart) != 0 {
		t.Errorf("expected no text label on plain link, got %+v", plainLink.TextAtArrowStart)
	}

	// 6. Verify unstaging ResourceTask cleans up ResourceTaskShape
	rt.Unstage(stage)
	stage.Commit()
	if len(stage.GetInstancesSorted[*models.ResourceTaskShape]()) != 0 {
		t.Errorf("expected ResourceTaskShape to be unstaged when ResourceTask is unstaged")
	}
}

func TestMigratedDataFilesParseCleanly(t *testing.T) {
	files, err := filepath.Glob("data/*.go")
	if err != nil {
		t.Fatalf("glob data/*.go failed: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("expected data/*.go files")
	}

	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			stage := models.NewStage("test_parse")
			err := stage.ParseAstFile(f, true)
			if err != nil {
				t.Fatalf("ParseAstFile(%q) failed: %v", f, err)
			}
			if filepath.Base(f) == "starline_program.go" {
				rts := stage.GetInstancesSorted[*models.ResourceTask]()
				if len(rts) != 1 {
					t.Fatalf("expected 1 migrated ResourceTask in starline_program.go, got %d", len(rts))
				}
				rtShapes := stage.GetInstancesSorted[*models.ResourceTaskShape]()
				if len(rtShapes) != 1 || rtShapes[0].ResourceTask != rts[0] {
					t.Fatalf("expected 1 migrated ResourceTaskShape pointing to ResourceTask in starline_program.go")
				}
			}
		})
	}
}

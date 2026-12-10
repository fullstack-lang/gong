package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/fullstack-lang/gong/dsm/process/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/process/go/models"
	tree_models "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var expectedProcessExamples = []string{
	"icao4444.go",
	"iso_42010_architecture.go",
	"lara.go",
	"order_to_cash.go",
	"simple.go",
}

func TestExamplesLoadAndMenu(t *testing.T) {
	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatalf("failed reading data/ directory: %v", err)
	}

	var gotExamples []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if filepath.Ext(name) != ".go" || name == "stage.go" {
			continue
		}
		gotExamples = append(gotExamples, name)
	}
	slices.Sort(gotExamples)

	if !slices.Equal(gotExamples, expectedProcessExamples) {
		t.Fatalf("expected 5 example files %v in data/, got %v", expectedProcessExamples, gotExamples)
	}

	models.DataFS = &dataFS
	defer func() {
		models.DataFS = nil
	}()

	for _, name := range expectedProcessExamples {
		path := filepath.Join("data", name)
		t.Run(name, func(t *testing.T) {
			stack := level1stack.NewLevel1StackDelta("verify_"+name, path, "", true, false, false)
			stager := models.NewStager(stack.R, stack.Stage, stack.Probe)

			libs := stack.Stage.GetInstancesSorted[*models.Library]()
			if len(libs) == 0 {
				t.Fatalf("expected at least 1 Library in %s", path)
			}
			processes := stack.Stage.GetInstancesSorted[*models.Process]()
			if len(processes) == 0 {
				t.Fatalf("expected at least 1 Process in %s", path)
			}
			tasks := stack.Stage.GetInstancesSorted[*models.Task]()
			if len(tasks) == 0 {
				t.Fatalf("expected at least 1 Task in %s", path)
			}
			diags := stack.Stage.GetInstancesSorted[*models.DiagramProcess]()
			if len(diags) == 0 {
				t.Fatalf("expected at least 1 DiagramProcess in %s", path)
			}

			var checkedDiag *models.DiagramProcess
			for _, d := range diags {
				if d.IsChecked {
					checkedDiag = d
					break
				}
			}
			if checkedDiag == nil {
				t.Fatalf("expected an active checked DiagramProcess in %s", path)
			}

			svgObj := stager.GetSvgObject()
			if svgObj == nil || len(svgObj.Layers) == 0 {
				t.Fatalf("expected rendered SVG object for checked diagram %q in %s", checkedDiag.Name, path)
			}
		})
	}

	// Verify Examples menu node in UI tree contains the 5 buttons and excludes stage.go
	menuStack := level1stack.NewLevel1StackDelta("verify_process_examples_menu", "data/stage.go", "", true, false, false)
	menuStager := models.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe)

	var examplesNode *tree_models.Node
	for node := range *menuStager.GetTreeStage().GetInstancesSet[*tree_models.Node]() {
		if node.Name == "Examples" {
			examplesNode = node
			break
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatal("expected 'Examples' node with non-nil Menu in UI tree")
	}

	var buttonNames []string
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Fatal("stage.go must be hidden from Examples menu")
		}
		buttonNames = append(buttonNames, btn.Name)
	}
	slices.Sort(buttonNames)
	if !slices.Equal(buttonNames, expectedProcessExamples) {
		t.Fatalf("expected 5 Examples menu buttons %v, got %v", expectedProcessExamples, buttonNames)
	}
}

// generated boilerplate code
// edit the file for adding other stages
package models

import (
	"net/http"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"

	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"
	load "github.com/fullstack-lang/gong/lib/load/go/models"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	ssg_stack "github.com/fullstack-lang/gong/lib/ssg/go/level1stack"
	ssg "github.com/fullstack-lang/gong/lib/ssg/go/models"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"
)

type Stager struct {
	stage      *Stage
	splitStage *split.Stage
	probeForm  ProbeIF

	buttonStage *button.Stage
	loadStage   *load.Stage
	loadStageMultistage *load.Stage
	ssgStage    *ssg.Stage
	svgStage    *svg.Stage
	treeStage   *tree.Stage // "treeStage" is the DSM mandatory name (to be changed)
	shapeFormStage *form.Stage

	productToLibrary map[*Product]*Library
	taskToLibrary    map[*Task]*Library

	svgObject *svg.SVG
	diagram   *Diagram // diagram is the current diagram being displayed

	persistanceFile string

	// DSM mandatory
	// map to navigate from abstract elements to all diagrams where they are displayed
	map_Element_Diagrams map[AbstractType][]DiagramIF

	// DSM mandatory
	fileName string // fileName is used to store the name of the file to load or save

}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	persistanceFile string,
) (stager *Stager) {
	return newStager(r, stage, probeForm, persistanceFile, false)
}

func NewEmbeddedStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	return newStager(r, stage, probeForm, "", true)
}

func newStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	persistanceFile string,
	embedded bool,
) (stager *Stager) {
	stager = new(Stager)

	stager.stage = stage
	stager.persistanceFile = persistanceFile
	stager.SetEmbedded(embedded)

	if embedded {
		stager.probeForm = stager.WrapEmbeddedProbe(probeForm)
	} else {
		stager.probeForm = probeForm
		// enable delta mode on the stage
		// so that changes are tracked and undo/redo are possible
		stage.SetDeltaMode(true)
	}

	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.SubStackName("tree"), "", "", "", true, true).Stage
	stager.treeStage.RegisterBeforeCommit(func(treeStage *tree.Stage) {
		for node := range *treeStage.GetInstancesSet[*tree.Node]() {
			EnsureRenameIsFirst(node)
		}
	})
	stager.ssgStage = ssg_stack.NewLevel1Stack(stager.SubStackName("ssg"), "", "", true, true).Stage
	stager.svgStage = svg_stack.NewStack(r, stager.SubStackName("svg"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("button"), "", "", "", true, true).Stage
	stager.shapeFormStage = form_stack.NewStack(r, stager.SubStackName("shapeFormStage"), "", "", "", true, true).Stage

	stager.createViews()

	// Setup your before commit sequence

	beforeCommit := func(stage *Stage) {
		stager.enforceSemantic()
	}
	afterCommit := func(stage *Stage) {
		stager.RefreshViews()
		stager.NotifyEmbeddedCommit()
	}

	stager.stage.RegisterBeforeCommit(beforeCommit)
	stager.stage.RegisterAfterCommit(afterCommit)
	beforeCommit(stager.stage)
	stager.RefreshViews()

	return
}

func (stager *Stager) RefreshViews() {
	stager.ux_tree() // DSM mandatory name, to be changed
	stager.svg()
	if !stager.IsEmbedded() {
		stager.button()
		stager.load()
	}
	if stager.probeForm != nil {
		stager.probeForm.Refresh()
	}
}

func (stager *Stager) GetSvgObject() *svg.SVG {
	return stager.svgObject
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage
}

func (stager *Stager) GetSvgStage() *svg.Stage {
	return stager.svgStage
}

func (stager *Stager) GetShapeFormStage() *form.Stage {
	return stager.shapeFormStage
}

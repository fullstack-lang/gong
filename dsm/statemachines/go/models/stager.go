// generated boilerplate code
// edit the file for adding other stages
package models

import (
	"net/http"
	"os"

	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	split "github.com/fullstack-lang/gong/lib/split/go/models"
	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"
)

type Stager struct {
	stage      *Stage
	splitStage *split.Stage

	treeObjectsSimulationStage *tree.Stage
	treeStage                  *tree.Stage // "treeStage" is the DSM mandatory name (to be changed)
	svgStage                   *svg.Stage
	loadStage                  *load.Stage
	loadStageMultistage        *load.Stage
	buttonTransitionsStage     *button.Stage
	buttonStage                *button.Stage
	shapeFormStage             *form.Stage

	// maps

	set_StartStates map[*State]struct{}

	map_state_nextStates map[*State][]*State

	map_stateMachine_objects map[*StateMachine][]*Object
	map_state_stateMachine   map[*State]*StateMachine
	map_diagram_stateMachine map[*Diagram]*StateMachine

	probeForm ProbeIF

	diagram                *Diagram
	svgObject              *svg.SVG
	map_SvgRect_StateShape map[*svg.Rect]*StateShape
	map_SvgRect_NoteShape  map[*svg.Rect]*NoteShape

	// DSM mandatory
	// map to navigate from abstract elements to all diagrams where they are displayed
	map_Element_Diagrams map[AbstractType][]*Diagram
	fileName             string

	// End of DSM Mandatory
}

func (stager *Stager) GetShapeFormStage() *form.Stage {
	return stager.shapeFormStage
}

func (stager *Stager) GetStage() *Stage {
	return stager.stage
}

// OnAfterUpdateButton implements models.Target.
func (stager *Stager) OnAfterUpdateButton() {

}

func (stager *Stager) GetButtonsStage() *button.Stage {
	return stager.buttonTransitionsStage
}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	fileName string,
) (stager *Stager) {
	return newStager(r, stage, probeForm, fileName, false)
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
	fileName string,
	embedded bool,
) (stager *Stager) {

	stager = new(Stager)

	stager.stage = stage
	stager.fileName = fileName
	stager.SetEmbedded(embedded)
	if embedded {
		stager.probeForm = stager.WrapEmbeddedProbe(probeForm)
	} else {
		stager.probeForm = probeForm
	}

	// the root split name is "" by convention for standalone applications
	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage

	stager.treeObjectsSimulationStage = tree_stack.NewStack(r, stager.SubStackName("objects"), "", "", "", true, true).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.SubStackName("diagrams"), "", "", "", true, true).Stage
	stager.svgStage = svg_stack.NewStack(r, stager.SubStackName("svg"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.buttonTransitionsStage = button_stack.NewStack(r, stager.SubStackName("transitions"), "", "", "", false, false).Stage
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("exportXL"), "", "", "", true, true).Stage
	stager.shapeFormStage = form_stack.NewStack(r, stager.SubStackName("shapeForm"), "", "", "", true, true).Stage

	stager.createViews()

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

	if !embedded {
		// hook the stage on a kill command
		stage.OnAfterKillCreateCallback = &OnAfterKillCreateCallback{}
	}

	return
}

func (stager *Stager) RefreshViews() {
	stager.treeSimulation()
	stager.buttonSimulation()
	if !stager.IsEmbedded() {
		stager.button()
		stager.load()
	}
	stager.svg()
	stager.ux_tree()
	if stager.probeForm != nil {
		stager.probeForm.Refresh()
	}
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage
}

func (stager *Stager) GetSvgStage() *svg.Stage {
	return stager.svgStage
}

type Kill struct {
	Name string
}

type OnAfterKillCreateCallback struct {
}

// OnAfterCreate implements OnAfterCreateInterface.
func (o *OnAfterKillCreateCallback) OnAfterCreate(stage *Stage, instance *Kill) {
	os.Exit(0)
}

type OnInitCommitFromBackCallback struct {
	stager *Stager
}

func (stager *Stager) GetSvgObject() *svg.SVG {
	return stager.svgObject
}

func (stager *Stager) getNbPixPerCharacter() float64 {
	if root := stager.getRootLibrary(); root != nil && root.NbPixPerCharacter > 0 {
		return root.NbPixPerCharacter
	}
	return 8.0
}

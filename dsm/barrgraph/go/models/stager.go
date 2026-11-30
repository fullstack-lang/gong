// generated boilerplate code
// edit the file for adding other stages
package models

import (
	"net/http"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"

	ssg_stack "github.com/fullstack-lang/gong/lib/ssg/go/level1stack"
	ssg "github.com/fullstack-lang/gong/lib/ssg/go/models"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"

	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
	markdown_stack "github.com/fullstack-lang/gong/lib/markdown/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"
)

type Stager struct {
	stage       *Stage
	splitStage  *split.Stage
	asSplitArea *split.AsSplitArea

	svgStage  *svg.Stage
	svgObject *svg.SVG

	ssgStage  *ssg.Stage
	treeStage *tree.Stage

	loadStage           *load.Stage
	loadStageMultistage *load.Stage
	fileName            string // fileName is used to store the name of the file to load or save
	buttonStage         *button.Stage
	markdownStage       *markdown.Stage
	shapeFormStage      *form.Stage

	probeForm ProbeIF

	desk *Desk

	// necessary for "--dsm"
	map_Element_Diagrams map[AbstractType][]*Diagram
}

func NewStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	return newStager(r, stage, probeForm, false)
}

func NewEmbeddedStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
) (stager *Stager) {
	return newStager(r, stage, probeForm, true)
}

func newStager(
	r *http.ServeMux,
	stage *Stage,
	probeForm ProbeIF,
	embedded bool,
) (stager *Stager) {
	stager = new(Stager)
	stager.stage = stage
	stager.SetEmbedded(embedded)
	if embedded {
		stager.probeForm = stager.WrapEmbeddedProbe(probeForm)
	} else {
		stager.probeForm = probeForm
		stage.SetDeltaMode(true)
	}

	// the root split name is "" by convention for standalone applications
	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage

	stager.svgStage = svg_stack.NewStack(r, stager.SubStackName("svg"), "", "", "", true, true).Stage
	stager.ssgStage = ssg_stack.NewLevel1Stack(stager.SubStackName("ssg"), "", "", true, true).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.SubStackName("tree"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("button"), "", "", "", true, true).Stage
	stager.markdownStage = markdown_stack.NewStack(r, stager.SubStackName("markdown"), "", "", "", true, true).Stage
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

	return
}

func (stager *Stager) RefreshViews() {
	stager.ux_tree()
	stager.ux_svg()
	if !stager.IsEmbedded() {
		stager.button()
		stager.load()
	}
	stager.ux_markdown()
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

func (stager *Stager) GetAsSplitArea() (asSplitArea *split.AsSplitArea) {
	asSplitArea = stager.asSplitArea
	return
}

func (stager *Stager) GetGongtreeStage() *tree.Stage {
	return stager.treeStage
}

func (stager *Stager) GetSvgObject() *svg.SVG {
	return stager.svgObject
}

func (stager *Stager) GetShapeFormStage() *form.Stage {
	return stager.shapeFormStage
}

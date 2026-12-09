// generated boilerplate code
// edit the file for adding other stages
package models

import (
	"net/http"

	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"

	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"
	load "github.com/fullstack-lang/gong/lib/load/go/models"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"
)

type Stager struct {
	stage                 *Stage
	splitStage            *split.Stage
	wbStructureSplitStage *split.Stage
	corrSplitStage        *split.Stage
	wbProcessSplitStage   *split.Stage
	probeForm             ProbeIF

	treeStage           *tree.Stage
	svgStage            *svg.Stage
	loadStage           *load.Stage
	loadStageMultistage *load.Stage
	buttonStage         *button.Stage
	shapeFormStage      *form.Stage

	// Embedded base DSM Stagers when running as the root composing Multi-DSM
	processStager   *process.Stager
	structureStager *structure.Stager

	svgObject    *svg.SVG
	diagramArchi *DiagramArchi
	fileName     string

	map_Element_Diagrams map[AbstractType][]DiagramIF
	map_SvgRect_Target   map[*svg.Rect]any
	expandedTreeKeys     map[string]bool
}

func (stager *Stager) GetShapeFormStage() *form.Stage {
	return stager.shapeFormStage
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

func (stager *Stager) GetProcessStager() *process.Stager {
	return stager.processStager
}

func (stager *Stager) GetStructureStager() *structure.Stager {
	return stager.structureStager
}

func (stager *Stager) GetCorrSplitStage() *split.Stage {
	return stager.corrSplitStage
}

func (stager *Stager) GetWbStructureSplitStage() *split.Stage {
	return stager.wbStructureSplitStage
}

func (stager *Stager) GetWbProcessSplitStage() *split.Stage {
	return stager.wbProcessSplitStage
}

func (stager *Stager) exportWebsite() {}

func (stager *Stager) RefreshViews() {
	stager.ux_tree()
	stager.svg()
	if !stager.IsEmbedded() {
		stager.button()
		stager.load()
	}
	if stager.probeForm != nil {
		stager.probeForm.Refresh()
	}
}

func (stager *Stager) getCurrentDiagram() *DiagramArchi {
	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramArchi]() {
		if diagram.IsChecked {
			return diagram
		}
	}
	return nil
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
	stager.map_SvgRect_Target = make(map[*svg.Rect]any)
	stager.expandedTreeKeys = make(map[string]bool)
	stager.SetEmbedded(embedded)
	if embedded {
		stager.probeForm = stager.WrapEmbeddedProbe(probeForm)
	} else {
		stager.probeForm = probeForm
		stage.SetDeltaMode(true)
	}

	// Ensure reverse Multi-DSM interfaces are synced before embedded base DSM views initialize
	if stage != nil {
		stage.SyncReverseInterfaces()
	}

	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage
	stager.wbStructureSplitStage = split_stack.NewStack(r, stager.SubStackName("wb-structure-split"), "", "", "", false, false).Stage
	stager.corrSplitStage = split_stack.NewStack(r, stager.SubStackName("corr-split"), "", "", "", false, false).Stage
	stager.wbProcessSplitStage = split_stack.NewStack(r, stager.SubStackName("wb-process-split"), "", "", "", false, false).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.SubStackName("tree"), "", "", "", true, true).Stage
	stager.treeStage.RegisterBeforeCommit(func(treeStage *tree.Stage) {
		for node := range *treeStage.GetInstancesSet[*tree.Node]() {
			EnsureRenameIsFirst(node)
		}
	})
	stager.svgStage = svg_stack.NewStack(r, stager.SubStackName("svg"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("button"), "", "", "", true, true).Stage
	stager.shapeFormStage = form_stack.NewStack(r, stager.SubStackName("shapeForm"), "", "", "", true, true).Stage

	if !embedded && stage != nil {
		if stage.StructureStage != nil {
			stager.structureStager = structure.NewEmbeddedStager(r, stage.StructureStage, probeForm)
		}
		if stage.ProcessStage != nil {
			stager.processStager = process.NewEmbeddedStager(r, stage.ProcessStage, probeForm)
		}
		stager.BindEmbeddedStagers(stager.structureStager, stager.processStager)
	}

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

	return stager
}

type BeforeCommitImplementation struct {
	stager *Stager
}

func (c *BeforeCommitImplementation) BeforeCommit(stage *Stage) {
}

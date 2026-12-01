// generated boilerplate code
// edit the file for adding other stages
package models

import (
	"net/http"

	split_stack "github.com/fullstack-lang/gong/lib/split/go/stack"

	tree_stack "github.com/fullstack-lang/gong/lib/tree/go/stack"

	split "github.com/fullstack-lang/gong/lib/split/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"

	ssg_stack "github.com/fullstack-lang/gong/lib/ssg/go/level1stack"
	ssg "github.com/fullstack-lang/gong/lib/ssg/go/models"

	svg "github.com/fullstack-lang/gong/lib/svg/go/models"
	svg_stack "github.com/fullstack-lang/gong/lib/svg/go/stack"

	load_fullstack "github.com/fullstack-lang/gong/lib/load/go/fullstack"
	load "github.com/fullstack-lang/gong/lib/load/go/models"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	button_stack "github.com/fullstack-lang/gong/lib/button/go/stack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	form_stack "github.com/fullstack-lang/gong/lib/form/go/stack"
)

type Stager struct {
	stage      *Stage
	splitStage *split.Stage
	probeForm  ProbeIF

	treeStage                *tree.Stage
	systemDiagramSvgStage    *svg.Stage
	structureDiagramSvgStage *svg.Stage
	ssgStage                 *ssg.Stage
	loadStage                *load.Stage
	loadStageMultistage      *load.Stage
	fileName                 string // fileName is used to store the name of the file to load or save
	buttonStage              *button.Stage
	shapeFormStage           *form.Stage

	svgObjectDiagramStructure *svg.SVG
	diagramStructure          *DiagramStructure // diagram is the current diagram being displayed

	// present in all "dsm" applications
	// map to navigate from abstract elements to all diagrams where they are displayed
	map_Element_Diagrams map[AbstractType][]*DiagramStructure

	// reverse map to navigate
	rm_Data_DataFlows          map[*Data][]*DataFlow
	rm_Resource_Parts          map[*Resource][]*Part
	rm_Protocol_DataFlows      map[*Protocol][]*DataFlow
	rm_Protocol_Ports          map[*Protocol][]*Port
	rm_ProtocolLayer_Protocols map[*ProtocolLayer][]*Protocol

	// previous protocol state on DataFlow and Port to detect interactive changes
	map_DataFlow_PrevProtocol    map[*DataFlow]*Protocol
	map_Port_PrevProtocol        map[*Port]*Protocol
	map_DataFlow_ProtocolTracked map[*DataFlow]bool
	map_Port_ProtocolTracked     map[*Port]bool

	// previous Type state on Part to revert newly introduced Part.Type cycles first
	map_Part_PrevType    map[*Part]*System
	map_Part_TypeTracked map[*Part]bool

	// previous slices on Note to detect newly added links in probe callbacks
	map_Note_PrevParts     map[*Note][]*Part
	map_Note_PrevPorts     map[*Note][]*Port
	map_Note_PrevDataFlows map[*Note][]*DataFlow

	// previous Datas slice on DataFlow to detect newly added Datas in probe callbacks
	map_DataFlow_PrevDatas map[*DataFlow][]*Data

	// transient UX tree state tracking which "Parts" nodes have their System-type picker expanded
	openPartsTypePickers map[partsTypePickerKey]bool

	// previous Part names to sync auto-named PartShapes when Part.Name is edited via form
	map_Part_PrevName map[*Part]string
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
	}

	// the root split name is "" by convention for standalone applications
	stager.splitStage = split_stack.NewStack(r, stager.RootOrEmbeddedSplitStackName(), "", "", "", false, false).Stage
	stager.treeStage = tree_stack.NewStack(r, stager.SubStackName("tree"), "", "", "", true, true).Stage
	stager.ssgStage = ssg_stack.NewLevel1Stack(stager.SubStackName("ssg"), "", "", true, true).Stage
	stager.systemDiagramSvgStage = svg_stack.NewStack(r, stager.SubStackName("system-diagram-svg"), "", "", "", true, true).Stage
	stager.structureDiagramSvgStage = svg_stack.NewStack(r, stager.SubStackName("structure-diagram-svg"), "", "", "", true, true).Stage
	stager.loadStage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("load"))
	stager.loadStageMultistage, _ = load_fullstack.NewStackInstance(r, stager.SubStackName("multistage"))
	stager.buttonStage = button_stack.NewStack(r, stager.SubStackName("button"), "", "", "", true, true).Stage
	stager.shapeFormStage = form_stack.NewStack(r, stager.SubStackName("shapeForm"), "", "", "", true, true).Stage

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

	return stager
}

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

func (stager *Stager) GetSvgStage() *svg.Stage {
	return stager.systemDiagramSvgStage
}

type BeforeCommitImplementation struct {
	stager *Stager
}

func (c *BeforeCommitImplementation) BeforeCommit(stage *Stage) {
}

func (stager *Stager) GetSvgObject() *svg.SVG {
	return stager.svgObjectDiagramStructure
}

func (stager *Stager) GetShapeFormStage() *form.Stage {
	return stager.shapeFormStage
}

func (stager *Stager) GetTreeStage() *tree.Stage {
	return stager.treeStage
}

func (stager *Stager) getCurrentDiagram() *DiagramStructure {
	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramStructure]() {
		if diagram.IsChecked {
			return diagram
		}
	}
	return nil
}

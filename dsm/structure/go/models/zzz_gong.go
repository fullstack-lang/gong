// generated code - do not edit
package models

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"
)

// can be used for
//
//	days := __gong__abs(int(int(inferedInstance.ComputedDuration.Hours()) / 24))
func __gong__abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

var (
	_ = __gong__abs
	_ = strings.Clone("")
)

type GongMarshallingMode = gong_runtime.GongMarshallingMode

const (
	// the whole stage is generated at each marshall. This is the default
	GongMarshallingNormal = gong_runtime.GongMarshallingNormal

	// only the last commit is append to the marshall file
	GongMarshallingAppendCommit = gong_runtime.GongMarshallingAppendCommit
)

type gongStageNavigationMode = gong_runtime.StageNavigationMode

const (
	GongNavigationModeNormal     = gong_runtime.GongNavigationModeNormal
	GongNavigationModeNavigating = gong_runtime.GongNavigationModeNavigating
)

const (
	GongProbeTreeSidebarSuffix           = gong_runtime.GongProbeTreeSidebarSuffix
	GongProbeNavigationTreeSidebarSuffix = gong_runtime.GongProbeNavigationTreeSidebarSuffix
	GongProbeTableSuffix                 = gong_runtime.GongProbeTableSuffix
	GongProbeNotificationTableSuffix     = gong_runtime.GongProbeNotificationTableSuffix
	GongProbeFormSuffix                  = gong_runtime.GongProbeFormSuffix
	GongProbeSplitSuffix                 = gong_runtime.GongProbeSplitSuffix
	GongProbeLoadSuffix                  = gong_runtime.GongProbeLoadSuffix
)

func (stage *Stage) GetProbeTreeSidebarStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeTreeSidebarSuffix
}

func (stage *Stage) GetProbeNavigationTreeSidebarStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeNavigationTreeSidebarSuffix
}

func (stage *Stage) GetProbeFormStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeFormSuffix
}

func (stage *Stage) GetProbeTableStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeTableSuffix
}

func (stage *Stage) GetProbeNotificationTableStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeNotificationTableSuffix
}

func (stage *Stage) GetProbeSplitStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeSplitSuffix
}

func (stage *Stage) GetProbeLoadStageName() string {
	return stage.GetType() + ":" + stage.GetName() + GongProbeLoadSuffix
}

// errUnkownEnum is returns when a value cannot match enum values
var (
	errUnkownEnum = errors.New("unkown enum")
	_             = errUnkownEnum
)

// needed to avoid when fmt package is not needed by generated code
var _ = fmt.Sprintf

// idem for math package when not need by generated code
var _ = math.E

// swagger:ignore
type __void any

// needed for creating set of instances in the stage
var (
	__member __void
	_        = __member
)

// MetaPackageImport represents a package import needed by a meta/diagram file
type MetaPackageImport struct {
	Alias string
	Path  string
}

// Stage enables storage of staged instances
type Stage struct {
	gong_runtime.StageCore

	// insertion point for definition of arrays registering instances
	AllocatedResourceShapes                map[*AllocatedResourceShape]struct{}
	AllocatedResourceShapes_instance       map[*AllocatedResourceShape]*AllocatedResourceShape
	AllocatedResourceShapes_mapString      map[string]*AllocatedResourceShape
	AllocatedResourceShapeOrder            uint
	AllocatedResourceShape_stagedOrder     map[*AllocatedResourceShape]uint
	AllocatedResourceShape_orderStaged     map[uint]*AllocatedResourceShape
	AllocatedResourceShapes_reference      map[*AllocatedResourceShape]*AllocatedResourceShape
	AllocatedResourceShapes_referenceOrder map[*AllocatedResourceShape]uint

	// insertion point for slice of pointers maps
	OnAfterAllocatedResourceShapeCreateCallback GongOnAfterCreateInterface[AllocatedResourceShape]
	OnAfterAllocatedResourceShapeUpdateCallback GongOnAfterUpdateInterface[AllocatedResourceShape]
	OnAfterAllocatedResourceShapeDeleteCallback GongOnAfterDeleteInterface[AllocatedResourceShape]

	AllocatedSystemShapes                map[*AllocatedSystemShape]struct{}
	AllocatedSystemShapes_instance       map[*AllocatedSystemShape]*AllocatedSystemShape
	AllocatedSystemShapes_mapString      map[string]*AllocatedSystemShape
	AllocatedSystemShapeOrder            uint
	AllocatedSystemShape_stagedOrder     map[*AllocatedSystemShape]uint
	AllocatedSystemShape_orderStaged     map[uint]*AllocatedSystemShape
	AllocatedSystemShapes_reference      map[*AllocatedSystemShape]*AllocatedSystemShape
	AllocatedSystemShapes_referenceOrder map[*AllocatedSystemShape]uint

	// insertion point for slice of pointers maps
	OnAfterAllocatedSystemShapeCreateCallback GongOnAfterCreateInterface[AllocatedSystemShape]
	OnAfterAllocatedSystemShapeUpdateCallback GongOnAfterUpdateInterface[AllocatedSystemShape]
	OnAfterAllocatedSystemShapeDeleteCallback GongOnAfterDeleteInterface[AllocatedSystemShape]

	ControlFlows                map[*ControlFlow]struct{}
	ControlFlows_instance       map[*ControlFlow]*ControlFlow
	ControlFlows_mapString      map[string]*ControlFlow
	ControlFlowOrder            uint
	ControlFlow_stagedOrder     map[*ControlFlow]uint
	ControlFlow_orderStaged     map[uint]*ControlFlow
	ControlFlows_reference      map[*ControlFlow]*ControlFlow
	ControlFlows_referenceOrder map[*ControlFlow]uint

	// insertion point for slice of pointers maps
	OnAfterControlFlowCreateCallback GongOnAfterCreateInterface[ControlFlow]
	OnAfterControlFlowUpdateCallback GongOnAfterUpdateInterface[ControlFlow]
	OnAfterControlFlowDeleteCallback GongOnAfterDeleteInterface[ControlFlow]

	ControlFlowShapes                map[*ControlFlowShape]struct{}
	ControlFlowShapes_instance       map[*ControlFlowShape]*ControlFlowShape
	ControlFlowShapes_mapString      map[string]*ControlFlowShape
	ControlFlowShapeOrder            uint
	ControlFlowShape_stagedOrder     map[*ControlFlowShape]uint
	ControlFlowShape_orderStaged     map[uint]*ControlFlowShape
	ControlFlowShapes_reference      map[*ControlFlowShape]*ControlFlowShape
	ControlFlowShapes_referenceOrder map[*ControlFlowShape]uint

	// insertion point for slice of pointers maps
	OnAfterControlFlowShapeCreateCallback GongOnAfterCreateInterface[ControlFlowShape]
	OnAfterControlFlowShapeUpdateCallback GongOnAfterUpdateInterface[ControlFlowShape]
	OnAfterControlFlowShapeDeleteCallback GongOnAfterDeleteInterface[ControlFlowShape]

	ControlPointShapes                map[*ControlPointShape]struct{}
	ControlPointShapes_instance       map[*ControlPointShape]*ControlPointShape
	ControlPointShapes_mapString      map[string]*ControlPointShape
	ControlPointShapeOrder            uint
	ControlPointShape_stagedOrder     map[*ControlPointShape]uint
	ControlPointShape_orderStaged     map[uint]*ControlPointShape
	ControlPointShapes_reference      map[*ControlPointShape]*ControlPointShape
	ControlPointShapes_referenceOrder map[*ControlPointShape]uint

	// insertion point for slice of pointers maps
	OnAfterControlPointShapeCreateCallback GongOnAfterCreateInterface[ControlPointShape]
	OnAfterControlPointShapeUpdateCallback GongOnAfterUpdateInterface[ControlPointShape]
	OnAfterControlPointShapeDeleteCallback GongOnAfterDeleteInterface[ControlPointShape]

	Datas                map[*Data]struct{}
	Datas_instance       map[*Data]*Data
	Datas_mapString      map[string]*Data
	DataOrder            uint
	Data_stagedOrder     map[*Data]uint
	Data_orderStaged     map[uint]*Data
	Datas_reference      map[*Data]*Data
	Datas_referenceOrder map[*Data]uint

	// insertion point for slice of pointers maps
	Data_SubDatas_reverseMap map[*Data]*Data

	OnAfterDataCreateCallback GongOnAfterCreateInterface[Data]
	OnAfterDataUpdateCallback GongOnAfterUpdateInterface[Data]
	OnAfterDataDeleteCallback GongOnAfterDeleteInterface[Data]

	DataFlows                map[*DataFlow]struct{}
	DataFlows_instance       map[*DataFlow]*DataFlow
	DataFlows_mapString      map[string]*DataFlow
	DataFlowOrder            uint
	DataFlow_stagedOrder     map[*DataFlow]uint
	DataFlow_orderStaged     map[uint]*DataFlow
	DataFlows_reference      map[*DataFlow]*DataFlow
	DataFlows_referenceOrder map[*DataFlow]uint

	// insertion point for slice of pointers maps
	DataFlow_Datas_reverseMap map[*Data]*DataFlow

	OnAfterDataFlowCreateCallback GongOnAfterCreateInterface[DataFlow]
	OnAfterDataFlowUpdateCallback GongOnAfterUpdateInterface[DataFlow]
	OnAfterDataFlowDeleteCallback GongOnAfterDeleteInterface[DataFlow]

	DataFlowShapes                map[*DataFlowShape]struct{}
	DataFlowShapes_instance       map[*DataFlowShape]*DataFlowShape
	DataFlowShapes_mapString      map[string]*DataFlowShape
	DataFlowShapeOrder            uint
	DataFlowShape_stagedOrder     map[*DataFlowShape]uint
	DataFlowShape_orderStaged     map[uint]*DataFlowShape
	DataFlowShapes_reference      map[*DataFlowShape]*DataFlowShape
	DataFlowShapes_referenceOrder map[*DataFlowShape]uint

	// insertion point for slice of pointers maps
	DataFlowShape_ControlPointShapes_reverseMap map[*ControlPointShape]*DataFlowShape

	OnAfterDataFlowShapeCreateCallback GongOnAfterCreateInterface[DataFlowShape]
	OnAfterDataFlowShapeUpdateCallback GongOnAfterUpdateInterface[DataFlowShape]
	OnAfterDataFlowShapeDeleteCallback GongOnAfterDeleteInterface[DataFlowShape]

	DataShapes                map[*DataShape]struct{}
	DataShapes_instance       map[*DataShape]*DataShape
	DataShapes_mapString      map[string]*DataShape
	DataShapeOrder            uint
	DataShape_stagedOrder     map[*DataShape]uint
	DataShape_orderStaged     map[uint]*DataShape
	DataShapes_reference      map[*DataShape]*DataShape
	DataShapes_referenceOrder map[*DataShape]uint

	// insertion point for slice of pointers maps
	OnAfterDataShapeCreateCallback GongOnAfterCreateInterface[DataShape]
	OnAfterDataShapeUpdateCallback GongOnAfterUpdateInterface[DataShape]
	OnAfterDataShapeDeleteCallback GongOnAfterDeleteInterface[DataShape]

	DiagramLayerStates                map[*DiagramLayerState]struct{}
	DiagramLayerStates_instance       map[*DiagramLayerState]*DiagramLayerState
	DiagramLayerStates_mapString      map[string]*DiagramLayerState
	DiagramLayerStateOrder            uint
	DiagramLayerState_stagedOrder     map[*DiagramLayerState]uint
	DiagramLayerState_orderStaged     map[uint]*DiagramLayerState
	DiagramLayerStates_reference      map[*DiagramLayerState]*DiagramLayerState
	DiagramLayerStates_referenceOrder map[*DiagramLayerState]uint

	// insertion point for slice of pointers maps
	OnAfterDiagramLayerStateCreateCallback GongOnAfterCreateInterface[DiagramLayerState]
	OnAfterDiagramLayerStateUpdateCallback GongOnAfterUpdateInterface[DiagramLayerState]
	OnAfterDiagramLayerStateDeleteCallback GongOnAfterDeleteInterface[DiagramLayerState]

	DiagramStructures                map[*DiagramStructure]struct{}
	DiagramStructures_instance       map[*DiagramStructure]*DiagramStructure
	DiagramStructures_mapString      map[string]*DiagramStructure
	DiagramStructureOrder            uint
	DiagramStructure_stagedOrder     map[*DiagramStructure]uint
	DiagramStructure_orderStaged     map[uint]*DiagramStructure
	DiagramStructures_reference      map[*DiagramStructure]*DiagramStructure
	DiagramStructures_referenceOrder map[*DiagramStructure]uint

	// insertion point for slice of pointers maps
	DiagramStructure_System_Shapes_reverseMap map[*SystemShape]*DiagramStructure

	DiagramStructure_SystemsWhoseNodeIsExpanded_reverseMap map[*System]*DiagramStructure

	DiagramStructure_Part_Shapes_reverseMap map[*PartShape]*DiagramStructure

	DiagramStructure_PartWhoseNodeIsExpanded_reverseMap map[*Part]*DiagramStructure

	DiagramStructure_ExternalPart_Shapes_reverseMap map[*ExternalPartShape]*DiagramStructure

	DiagramStructure_ExternalPartWhoseNodeIsExpanded_reverseMap map[*Part]*DiagramStructure

	DiagramStructure_ExternalPartsWhoseOutDataFlowsNodeIsExpanded_reverseMap map[*Part]*DiagramStructure

	DiagramStructure_ExternalPartsWhoseInDataFlowsNodeIsExpanded_reverseMap map[*Part]*DiagramStructure

	DiagramStructure_PortsWhoseNodeIsExpanded_reverseMap map[*Port]*DiagramStructure

	DiagramStructure_Port_Shapes_reverseMap map[*PortShape]*DiagramStructure

	DiagramStructure_ControlFlowsWhoseNodeIsExpanded_reverseMap map[*ControlFlow]*DiagramStructure

	DiagramStructure_ControlFlow_Shapes_reverseMap map[*ControlFlowShape]*DiagramStructure

	DiagramStructure_DataFlowsWhoseNodeIsExpanded_reverseMap map[*DataFlow]*DiagramStructure

	DiagramStructure_DataFlow_Shapes_reverseMap map[*DataFlowShape]*DiagramStructure

	DiagramStructure_DatasWhoseNodeIsExpanded_reverseMap map[*Data]*DiagramStructure

	DiagramStructure_Data_Shapes_reverseMap map[*DataShape]*DiagramStructure

	DiagramStructure_DataFlowsWhoseDataNodeIsExpanded_reverseMap map[*DataFlow]*DiagramStructure

	DiagramStructure_Protocol_Shapes_reverseMap map[*ProtocolShape]*DiagramStructure

	DiagramStructure_ProtocolLayer_Shapes_reverseMap map[*ProtocolLayerShape]*DiagramStructure

	DiagramStructure_DataFlowsWhoseProtocolNodeIsExpanded_reverseMap map[*DataFlow]*DiagramStructure

	DiagramStructure_AllocatedResourcesWhoseNodeIsExpanded_reverseMap map[*Resource]*DiagramStructure

	DiagramStructure_AllocatedResourceShapes_reverseMap map[*AllocatedResourceShape]*DiagramStructure

	DiagramStructure_AllocatedSystemesWhoseNodeIsExpanded_reverseMap map[*System]*DiagramStructure

	DiagramStructure_AllocatedSystemShapes_reverseMap map[*AllocatedSystemShape]*DiagramStructure

	DiagramStructure_Note_Shapes_reverseMap map[*NoteShape]*DiagramStructure

	DiagramStructure_NotesWhoseNodeIsExpanded_reverseMap map[*Note]*DiagramStructure

	DiagramStructure_NotePortShapes_reverseMap map[*NotePortShape]*DiagramStructure

	DiagramStructure_NotePartShapes_reverseMap map[*NotePartShape]*DiagramStructure

	DiagramStructure_NoteDataFlowShapes_reverseMap map[*NoteDataFlowShape]*DiagramStructure

	OnAfterDiagramStructureCreateCallback GongOnAfterCreateInterface[DiagramStructure]
	OnAfterDiagramStructureUpdateCallback GongOnAfterUpdateInterface[DiagramStructure]
	OnAfterDiagramStructureDeleteCallback GongOnAfterDeleteInterface[DiagramStructure]

	ExternalPartShapes                map[*ExternalPartShape]struct{}
	ExternalPartShapes_instance       map[*ExternalPartShape]*ExternalPartShape
	ExternalPartShapes_mapString      map[string]*ExternalPartShape
	ExternalPartShapeOrder            uint
	ExternalPartShape_stagedOrder     map[*ExternalPartShape]uint
	ExternalPartShape_orderStaged     map[uint]*ExternalPartShape
	ExternalPartShapes_reference      map[*ExternalPartShape]*ExternalPartShape
	ExternalPartShapes_referenceOrder map[*ExternalPartShape]uint

	// insertion point for slice of pointers maps
	OnAfterExternalPartShapeCreateCallback GongOnAfterCreateInterface[ExternalPartShape]
	OnAfterExternalPartShapeUpdateCallback GongOnAfterUpdateInterface[ExternalPartShape]
	OnAfterExternalPartShapeDeleteCallback GongOnAfterDeleteInterface[ExternalPartShape]

	LayerDefinitions                map[*LayerDefinition]struct{}
	LayerDefinitions_instance       map[*LayerDefinition]*LayerDefinition
	LayerDefinitions_mapString      map[string]*LayerDefinition
	LayerDefinitionOrder            uint
	LayerDefinition_stagedOrder     map[*LayerDefinition]uint
	LayerDefinition_orderStaged     map[uint]*LayerDefinition
	LayerDefinitions_reference      map[*LayerDefinition]*LayerDefinition
	LayerDefinitions_referenceOrder map[*LayerDefinition]uint

	// insertion point for slice of pointers maps
	LayerDefinition_Query_reverseMap map[*SemanticTag]*LayerDefinition

	OnAfterLayerDefinitionCreateCallback GongOnAfterCreateInterface[LayerDefinition]
	OnAfterLayerDefinitionUpdateCallback GongOnAfterUpdateInterface[LayerDefinition]
	OnAfterLayerDefinitionDeleteCallback GongOnAfterDeleteInterface[LayerDefinition]

	Librarys                map[*Library]struct{}
	Librarys_instance       map[*Library]*Library
	Librarys_mapString      map[string]*Library
	LibraryOrder            uint
	Library_stagedOrder     map[*Library]uint
	Library_orderStaged     map[uint]*Library
	Librarys_reference      map[*Library]*Library
	Librarys_referenceOrder map[*Library]uint

	// insertion point for slice of pointers maps
	Library_SubLibraries_reverseMap map[*Library]*Library

	Library_SubLibrariesWhoseNodeIsExpanded_reverseMap map[*Library]*Library

	Library_RootSystemes_reverseMap map[*System]*Library

	Library_SystemsWhoseNodeIsExpanded_reverseMap map[*System]*Library

	Library_RootDataFlows_reverseMap map[*DataFlow]*Library

	Library_DataFlowsWhoseNodeIsExpanded_reverseMap map[*DataFlow]*Library

	Library_RootDatas_reverseMap map[*Data]*Library

	Library_DatasWhoseNodeIsExpanded_reverseMap map[*Data]*Library

	Library_RootProtocols_reverseMap map[*Protocol]*Library

	Library_ProtocolsWhoseNodeIsExpanded_reverseMap map[*Protocol]*Library

	Library_RootProtocolLayers_reverseMap map[*ProtocolLayer]*Library

	Library_ProtocolLayersWhoseNodeIsExpanded_reverseMap map[*ProtocolLayer]*Library

	Library_RootResources_reverseMap map[*Resource]*Library

	Library_ResourcesWhoseNodeIsExpanded_reverseMap map[*Resource]*Library

	Library_PartsWhoseNodeIsExpanded_reverseMap map[*Part]*Library

	Library_RootNotes_reverseMap map[*Note]*Library

	Library_NotesWhoseNodeIsExpanded_reverseMap map[*Note]*Library

	OnAfterLibraryCreateCallback GongOnAfterCreateInterface[Library]
	OnAfterLibraryUpdateCallback GongOnAfterUpdateInterface[Library]
	OnAfterLibraryDeleteCallback GongOnAfterDeleteInterface[Library]

	Notes                map[*Note]struct{}
	Notes_instance       map[*Note]*Note
	Notes_mapString      map[string]*Note
	NoteOrder            uint
	Note_stagedOrder     map[*Note]uint
	Note_orderStaged     map[uint]*Note
	Notes_reference      map[*Note]*Note
	Notes_referenceOrder map[*Note]uint

	// insertion point for slice of pointers maps
	Note_Parts_reverseMap map[*Part]*Note

	Note_Ports_reverseMap map[*Port]*Note

	Note_DataFlows_reverseMap map[*DataFlow]*Note

	OnAfterNoteCreateCallback GongOnAfterCreateInterface[Note]
	OnAfterNoteUpdateCallback GongOnAfterUpdateInterface[Note]
	OnAfterNoteDeleteCallback GongOnAfterDeleteInterface[Note]

	NoteDataFlowShapes                map[*NoteDataFlowShape]struct{}
	NoteDataFlowShapes_instance       map[*NoteDataFlowShape]*NoteDataFlowShape
	NoteDataFlowShapes_mapString      map[string]*NoteDataFlowShape
	NoteDataFlowShapeOrder            uint
	NoteDataFlowShape_stagedOrder     map[*NoteDataFlowShape]uint
	NoteDataFlowShape_orderStaged     map[uint]*NoteDataFlowShape
	NoteDataFlowShapes_reference      map[*NoteDataFlowShape]*NoteDataFlowShape
	NoteDataFlowShapes_referenceOrder map[*NoteDataFlowShape]uint

	// insertion point for slice of pointers maps
	OnAfterNoteDataFlowShapeCreateCallback GongOnAfterCreateInterface[NoteDataFlowShape]
	OnAfterNoteDataFlowShapeUpdateCallback GongOnAfterUpdateInterface[NoteDataFlowShape]
	OnAfterNoteDataFlowShapeDeleteCallback GongOnAfterDeleteInterface[NoteDataFlowShape]

	NotePartShapes                map[*NotePartShape]struct{}
	NotePartShapes_instance       map[*NotePartShape]*NotePartShape
	NotePartShapes_mapString      map[string]*NotePartShape
	NotePartShapeOrder            uint
	NotePartShape_stagedOrder     map[*NotePartShape]uint
	NotePartShape_orderStaged     map[uint]*NotePartShape
	NotePartShapes_reference      map[*NotePartShape]*NotePartShape
	NotePartShapes_referenceOrder map[*NotePartShape]uint

	// insertion point for slice of pointers maps
	OnAfterNotePartShapeCreateCallback GongOnAfterCreateInterface[NotePartShape]
	OnAfterNotePartShapeUpdateCallback GongOnAfterUpdateInterface[NotePartShape]
	OnAfterNotePartShapeDeleteCallback GongOnAfterDeleteInterface[NotePartShape]

	NotePortShapes                map[*NotePortShape]struct{}
	NotePortShapes_instance       map[*NotePortShape]*NotePortShape
	NotePortShapes_mapString      map[string]*NotePortShape
	NotePortShapeOrder            uint
	NotePortShape_stagedOrder     map[*NotePortShape]uint
	NotePortShape_orderStaged     map[uint]*NotePortShape
	NotePortShapes_reference      map[*NotePortShape]*NotePortShape
	NotePortShapes_referenceOrder map[*NotePortShape]uint

	// insertion point for slice of pointers maps
	OnAfterNotePortShapeCreateCallback GongOnAfterCreateInterface[NotePortShape]
	OnAfterNotePortShapeUpdateCallback GongOnAfterUpdateInterface[NotePortShape]
	OnAfterNotePortShapeDeleteCallback GongOnAfterDeleteInterface[NotePortShape]

	NoteShapes                map[*NoteShape]struct{}
	NoteShapes_instance       map[*NoteShape]*NoteShape
	NoteShapes_mapString      map[string]*NoteShape
	NoteShapeOrder            uint
	NoteShape_stagedOrder     map[*NoteShape]uint
	NoteShape_orderStaged     map[uint]*NoteShape
	NoteShapes_reference      map[*NoteShape]*NoteShape
	NoteShapes_referenceOrder map[*NoteShape]uint

	// insertion point for slice of pointers maps
	OnAfterNoteShapeCreateCallback GongOnAfterCreateInterface[NoteShape]
	OnAfterNoteShapeUpdateCallback GongOnAfterUpdateInterface[NoteShape]
	OnAfterNoteShapeDeleteCallback GongOnAfterDeleteInterface[NoteShape]

	Parts                map[*Part]struct{}
	Parts_instance       map[*Part]*Part
	Parts_mapString      map[string]*Part
	PartOrder            uint
	Part_stagedOrder     map[*Part]uint
	Part_orderStaged     map[uint]*Part
	Parts_reference      map[*Part]*Part
	Parts_referenceOrder map[*Part]uint

	// insertion point for slice of pointers maps
	Part_Ports_reverseMap map[*Port]*Part

	Part_ControlFlows_reverseMap map[*ControlFlow]*Part

	Part_PortWhoseOutControlFlowsNodeIsExpanded_reverseMap map[*Port]*Part

	Part_PortWhoseInControlFlowsNodeIsExpanded_reverseMap map[*Port]*Part

	Part_PortWhoseOutDataFlowsNodeIsExpanded_reverseMap map[*Port]*Part

	Part_PortWhoseInDataFlowsNodeIsExpanded_reverseMap map[*Port]*Part

	Part_PartAnchoredPath_reverseMap map[*PartAnchoredPath]*Part

	OnAfterPartCreateCallback GongOnAfterCreateInterface[Part]
	OnAfterPartUpdateCallback GongOnAfterUpdateInterface[Part]
	OnAfterPartDeleteCallback GongOnAfterDeleteInterface[Part]

	PartAnchoredPaths                map[*PartAnchoredPath]struct{}
	PartAnchoredPaths_instance       map[*PartAnchoredPath]*PartAnchoredPath
	PartAnchoredPaths_mapString      map[string]*PartAnchoredPath
	PartAnchoredPathOrder            uint
	PartAnchoredPath_stagedOrder     map[*PartAnchoredPath]uint
	PartAnchoredPath_orderStaged     map[uint]*PartAnchoredPath
	PartAnchoredPaths_reference      map[*PartAnchoredPath]*PartAnchoredPath
	PartAnchoredPaths_referenceOrder map[*PartAnchoredPath]uint

	// insertion point for slice of pointers maps
	OnAfterPartAnchoredPathCreateCallback GongOnAfterCreateInterface[PartAnchoredPath]
	OnAfterPartAnchoredPathUpdateCallback GongOnAfterUpdateInterface[PartAnchoredPath]
	OnAfterPartAnchoredPathDeleteCallback GongOnAfterDeleteInterface[PartAnchoredPath]

	PartShapes                map[*PartShape]struct{}
	PartShapes_instance       map[*PartShape]*PartShape
	PartShapes_mapString      map[string]*PartShape
	PartShapeOrder            uint
	PartShape_stagedOrder     map[*PartShape]uint
	PartShape_orderStaged     map[uint]*PartShape
	PartShapes_reference      map[*PartShape]*PartShape
	PartShapes_referenceOrder map[*PartShape]uint

	// insertion point for slice of pointers maps
	PartShape_SubPartsWhoseNodeIsExpanded_reverseMap map[*Part]*PartShape

	PartShape_PortsWhoseNodeIsExpanded_reverseMap map[*Port]*PartShape

	PartShape_ControlFlowsWhoseNodeIsExpanded_reverseMap map[*ControlFlow]*PartShape

	PartShape_DataFlowsWhoseNodeIsExpanded_reverseMap map[*DataFlow]*PartShape

	OnAfterPartShapeCreateCallback GongOnAfterCreateInterface[PartShape]
	OnAfterPartShapeUpdateCallback GongOnAfterUpdateInterface[PartShape]
	OnAfterPartShapeDeleteCallback GongOnAfterDeleteInterface[PartShape]

	Ports                map[*Port]struct{}
	Ports_instance       map[*Port]*Port
	Ports_mapString      map[string]*Port
	PortOrder            uint
	Port_stagedOrder     map[*Port]uint
	Port_orderStaged     map[uint]*Port
	Ports_reference      map[*Port]*Port
	Ports_referenceOrder map[*Port]uint

	// insertion point for slice of pointers maps
	OnAfterPortCreateCallback GongOnAfterCreateInterface[Port]
	OnAfterPortUpdateCallback GongOnAfterUpdateInterface[Port]
	OnAfterPortDeleteCallback GongOnAfterDeleteInterface[Port]

	PortShapes                map[*PortShape]struct{}
	PortShapes_instance       map[*PortShape]*PortShape
	PortShapes_mapString      map[string]*PortShape
	PortShapeOrder            uint
	PortShape_stagedOrder     map[*PortShape]uint
	PortShape_orderStaged     map[uint]*PortShape
	PortShapes_reference      map[*PortShape]*PortShape
	PortShapes_referenceOrder map[*PortShape]uint

	// insertion point for slice of pointers maps
	OnAfterPortShapeCreateCallback GongOnAfterCreateInterface[PortShape]
	OnAfterPortShapeUpdateCallback GongOnAfterUpdateInterface[PortShape]
	OnAfterPortShapeDeleteCallback GongOnAfterDeleteInterface[PortShape]

	Protocols                map[*Protocol]struct{}
	Protocols_instance       map[*Protocol]*Protocol
	Protocols_mapString      map[string]*Protocol
	ProtocolOrder            uint
	Protocol_stagedOrder     map[*Protocol]uint
	Protocol_orderStaged     map[uint]*Protocol
	Protocols_reference      map[*Protocol]*Protocol
	Protocols_referenceOrder map[*Protocol]uint

	// insertion point for slice of pointers maps
	Protocol_ProtocolLayers_reverseMap map[*ProtocolLayer]*Protocol

	OnAfterProtocolCreateCallback GongOnAfterCreateInterface[Protocol]
	OnAfterProtocolUpdateCallback GongOnAfterUpdateInterface[Protocol]
	OnAfterProtocolDeleteCallback GongOnAfterDeleteInterface[Protocol]

	ProtocolLayers                map[*ProtocolLayer]struct{}
	ProtocolLayers_instance       map[*ProtocolLayer]*ProtocolLayer
	ProtocolLayers_mapString      map[string]*ProtocolLayer
	ProtocolLayerOrder            uint
	ProtocolLayer_stagedOrder     map[*ProtocolLayer]uint
	ProtocolLayer_orderStaged     map[uint]*ProtocolLayer
	ProtocolLayers_reference      map[*ProtocolLayer]*ProtocolLayer
	ProtocolLayers_referenceOrder map[*ProtocolLayer]uint

	// insertion point for slice of pointers maps
	OnAfterProtocolLayerCreateCallback GongOnAfterCreateInterface[ProtocolLayer]
	OnAfterProtocolLayerUpdateCallback GongOnAfterUpdateInterface[ProtocolLayer]
	OnAfterProtocolLayerDeleteCallback GongOnAfterDeleteInterface[ProtocolLayer]

	ProtocolLayerShapes                map[*ProtocolLayerShape]struct{}
	ProtocolLayerShapes_instance       map[*ProtocolLayerShape]*ProtocolLayerShape
	ProtocolLayerShapes_mapString      map[string]*ProtocolLayerShape
	ProtocolLayerShapeOrder            uint
	ProtocolLayerShape_stagedOrder     map[*ProtocolLayerShape]uint
	ProtocolLayerShape_orderStaged     map[uint]*ProtocolLayerShape
	ProtocolLayerShapes_reference      map[*ProtocolLayerShape]*ProtocolLayerShape
	ProtocolLayerShapes_referenceOrder map[*ProtocolLayerShape]uint

	// insertion point for slice of pointers maps
	OnAfterProtocolLayerShapeCreateCallback GongOnAfterCreateInterface[ProtocolLayerShape]
	OnAfterProtocolLayerShapeUpdateCallback GongOnAfterUpdateInterface[ProtocolLayerShape]
	OnAfterProtocolLayerShapeDeleteCallback GongOnAfterDeleteInterface[ProtocolLayerShape]

	ProtocolShapes                map[*ProtocolShape]struct{}
	ProtocolShapes_instance       map[*ProtocolShape]*ProtocolShape
	ProtocolShapes_mapString      map[string]*ProtocolShape
	ProtocolShapeOrder            uint
	ProtocolShape_stagedOrder     map[*ProtocolShape]uint
	ProtocolShape_orderStaged     map[uint]*ProtocolShape
	ProtocolShapes_reference      map[*ProtocolShape]*ProtocolShape
	ProtocolShapes_referenceOrder map[*ProtocolShape]uint

	// insertion point for slice of pointers maps
	OnAfterProtocolShapeCreateCallback GongOnAfterCreateInterface[ProtocolShape]
	OnAfterProtocolShapeUpdateCallback GongOnAfterUpdateInterface[ProtocolShape]
	OnAfterProtocolShapeDeleteCallback GongOnAfterDeleteInterface[ProtocolShape]

	Resources                map[*Resource]struct{}
	Resources_instance       map[*Resource]*Resource
	Resources_mapString      map[string]*Resource
	ResourceOrder            uint
	Resource_stagedOrder     map[*Resource]uint
	Resource_orderStaged     map[uint]*Resource
	Resources_reference      map[*Resource]*Resource
	Resources_referenceOrder map[*Resource]uint

	// insertion point for slice of pointers maps
	OnAfterResourceCreateCallback GongOnAfterCreateInterface[Resource]
	OnAfterResourceUpdateCallback GongOnAfterUpdateInterface[Resource]
	OnAfterResourceDeleteCallback GongOnAfterDeleteInterface[Resource]

	SemanticTags                map[*SemanticTag]struct{}
	SemanticTags_instance       map[*SemanticTag]*SemanticTag
	SemanticTags_mapString      map[string]*SemanticTag
	SemanticTagOrder            uint
	SemanticTag_stagedOrder     map[*SemanticTag]uint
	SemanticTag_orderStaged     map[uint]*SemanticTag
	SemanticTags_reference      map[*SemanticTag]*SemanticTag
	SemanticTags_referenceOrder map[*SemanticTag]uint

	// insertion point for slice of pointers maps
	SemanticTag_Parts_reverseMap map[*Part]*SemanticTag

	OnAfterSemanticTagCreateCallback GongOnAfterCreateInterface[SemanticTag]
	OnAfterSemanticTagUpdateCallback GongOnAfterUpdateInterface[SemanticTag]
	OnAfterSemanticTagDeleteCallback GongOnAfterDeleteInterface[SemanticTag]

	Systems                map[*System]struct{}
	Systems_instance       map[*System]*System
	Systems_mapString      map[string]*System
	SystemOrder            uint
	System_stagedOrder     map[*System]uint
	System_orderStaged     map[uint]*System
	Systems_reference      map[*System]*System
	Systems_referenceOrder map[*System]uint

	// insertion point for slice of pointers maps
	System_DiagramStructures_reverseMap map[*DiagramStructure]*System

	System_DiagramStructureWhoseNodeIsExpanded_reverseMap map[*DiagramStructure]*System

	System_SubSystemes_reverseMap map[*System]*System

	System_Parts_reverseMap map[*Part]*System

	System_PartWhoseNodeIsExpanded_reverseMap map[*Part]*System

	System_DataFlows_reverseMap map[*DataFlow]*System

	System_ExternalParts_reverseMap map[*Part]*System

	System_ExternalPartWhoseNodeIsExpanded_reverseMap map[*Part]*System

	OnAfterSystemCreateCallback GongOnAfterCreateInterface[System]
	OnAfterSystemUpdateCallback GongOnAfterUpdateInterface[System]
	OnAfterSystemDeleteCallback GongOnAfterDeleteInterface[System]

	SystemShapes                map[*SystemShape]struct{}
	SystemShapes_instance       map[*SystemShape]*SystemShape
	SystemShapes_mapString      map[string]*SystemShape
	SystemShapeOrder            uint
	SystemShape_stagedOrder     map[*SystemShape]uint
	SystemShape_orderStaged     map[uint]*SystemShape
	SystemShapes_reference      map[*SystemShape]*SystemShape
	SystemShapes_referenceOrder map[*SystemShape]uint

	// insertion point for slice of pointers maps
	OnAfterSystemShapeCreateCallback GongOnAfterCreateInterface[SystemShape]
	OnAfterSystemShapeUpdateCallback GongOnAfterUpdateInterface[SystemShape]
	OnAfterSystemShapeDeleteCallback GongOnAfterDeleteInterface[SystemShape]

	BackRepo GongBackRepoInterface

	// if set will be called before each commit to the back repo
	OnInitCommitCallback          GongOnInitCommitInterface
	OnInitCommitFromFrontCallback GongOnInitCommitInterface
	OnInitCommitFromBackCallback  GongOnInitCommitInterface

	// store the number of instance per gongstruct
	Map_GongStructName_InstancesNb map[string]int

	// store meta package import
	MetaPackageImportPath  string
	MetaPackageImportAlias string
	MetaPackageImports     []*MetaPackageImport

	// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
	// map to enable docLink renaming when an identifier is renamed
	Map_DocLink_Renaming map[string]GONG__Identifier
	// the to be removed stops here

	// store the stage order of each instance in order to
	// preserve this order when serializing them
	// insertion point for order fields declaration
	// end of insertion point

	// GongUnmarshallers is the registry of all model unmarshallers
	GongUnmarshallers map[string]GongModelUnmarshaller

	// probeIF is the interface to the probe that allows log
	// commit event to the probe
	probeIF GongProbeIF
}

type GongStage = Stage

// RegisterBeforeCommit adds a hook that runs before the commit happens
func (s *Stage) RegisterBeforeCommit(hook func(stage *Stage)) {
	s.StageCore.RegisterBeforeCommitHook(func() { hook(s) })
}

// RegisterAfterCommit adds a hook that runs after the commit succeeds
func (s *Stage) RegisterAfterCommit(hook func(stage *Stage)) {
	s.StageCore.RegisterAfterCommitHook(func() { hook(s) })
}

// ApplyBackwardCommit applies the commit before the current one
func (stage *Stage) ApplyBackwardCommit() error {
	return stage.StageCore.ApplyBackwardCommit(stage.ParseAstString, stage.ComputeReferenceAndOrders)
}

// ApplyForwardCommit applies the commit after the current one
func (stage *Stage) ApplyForwardCommit() error {
	return stage.StageCore.ApplyForwardCommit(stage.ParseAstString, stage.ComputeReferenceAndOrders)
}

// ResetHard removes the more recent
// commitsBehind forward/backward Commits from the
// stage
func (stage *Stage) ResetHard() {
	stage.StageCore.ResetHardCore()

	stage.ComputeInstancesNb()
	if stage.OnInitCommitCallback != nil {
		stage.OnInitCommitCallback.BeforeCommit(stage)
	}
	if stage.OnInitCommitFromBackCallback != nil {
		stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
	}

	// 1. Run all Before Commit hooks
	stage.StageCore.RunBeforeCommitHooks()

	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

// Squash removes all commits and marshals the stage as a single commit
func (stage *Stage) Squash() {
	stage.Clean()
	stage.GongSquashSubStages(make(map[any]bool))
	stage.StageCore.SquashCore()

	// insertion point for clear references
	__gong__clearReferences(&stage.AllocatedResourceShapes_reference, &stage.AllocatedResourceShapes_instance, &stage.AllocatedResourceShapes_referenceOrder)

	__gong__clearReferences(&stage.AllocatedSystemShapes_reference, &stage.AllocatedSystemShapes_instance, &stage.AllocatedSystemShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlFlows_reference, &stage.ControlFlows_instance, &stage.ControlFlows_referenceOrder)

	__gong__clearReferences(&stage.ControlFlowShapes_reference, &stage.ControlFlowShapes_instance, &stage.ControlFlowShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlPointShapes_reference, &stage.ControlPointShapes_instance, &stage.ControlPointShapes_referenceOrder)

	__gong__clearReferences(&stage.Datas_reference, &stage.Datas_instance, &stage.Datas_referenceOrder)

	__gong__clearReferences(&stage.DataFlows_reference, &stage.DataFlows_instance, &stage.DataFlows_referenceOrder)

	__gong__clearReferences(&stage.DataFlowShapes_reference, &stage.DataFlowShapes_instance, &stage.DataFlowShapes_referenceOrder)

	__gong__clearReferences(&stage.DataShapes_reference, &stage.DataShapes_instance, &stage.DataShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramLayerStates_reference, &stage.DiagramLayerStates_instance, &stage.DiagramLayerStates_referenceOrder)

	__gong__clearReferences(&stage.DiagramStructures_reference, &stage.DiagramStructures_instance, &stage.DiagramStructures_referenceOrder)

	__gong__clearReferences(&stage.ExternalPartShapes_reference, &stage.ExternalPartShapes_instance, &stage.ExternalPartShapes_referenceOrder)

	__gong__clearReferences(&stage.LayerDefinitions_reference, &stage.LayerDefinitions_instance, &stage.LayerDefinitions_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Notes_reference, &stage.Notes_instance, &stage.Notes_referenceOrder)

	__gong__clearReferences(&stage.NoteDataFlowShapes_reference, &stage.NoteDataFlowShapes_instance, &stage.NoteDataFlowShapes_referenceOrder)

	__gong__clearReferences(&stage.NotePartShapes_reference, &stage.NotePartShapes_instance, &stage.NotePartShapes_referenceOrder)

	__gong__clearReferences(&stage.NotePortShapes_reference, &stage.NotePortShapes_instance, &stage.NotePortShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteShapes_reference, &stage.NoteShapes_instance, &stage.NoteShapes_referenceOrder)

	__gong__clearReferences(&stage.Parts_reference, &stage.Parts_instance, &stage.Parts_referenceOrder)

	__gong__clearReferences(&stage.PartAnchoredPaths_reference, &stage.PartAnchoredPaths_instance, &stage.PartAnchoredPaths_referenceOrder)

	__gong__clearReferences(&stage.PartShapes_reference, &stage.PartShapes_instance, &stage.PartShapes_referenceOrder)

	__gong__clearReferences(&stage.Ports_reference, &stage.Ports_instance, &stage.Ports_referenceOrder)

	__gong__clearReferences(&stage.PortShapes_reference, &stage.PortShapes_instance, &stage.PortShapes_referenceOrder)

	__gong__clearReferences(&stage.Protocols_reference, &stage.Protocols_instance, &stage.Protocols_referenceOrder)

	__gong__clearReferences(&stage.ProtocolLayers_reference, &stage.ProtocolLayers_instance, &stage.ProtocolLayers_referenceOrder)

	__gong__clearReferences(&stage.ProtocolLayerShapes_reference, &stage.ProtocolLayerShapes_instance, &stage.ProtocolLayerShapes_referenceOrder)

	__gong__clearReferences(&stage.ProtocolShapes_reference, &stage.ProtocolShapes_instance, &stage.ProtocolShapes_referenceOrder)

	__gong__clearReferences(&stage.Resources_reference, &stage.Resources_instance, &stage.Resources_referenceOrder)

	__gong__clearReferences(&stage.SemanticTags_reference, &stage.SemanticTags_instance, &stage.SemanticTags_referenceOrder)

	__gong__clearReferences(&stage.Systems_reference, &stage.Systems_instance, &stage.Systems_referenceOrder)

	__gong__clearReferences(&stage.SystemShapes_reference, &stage.SystemShapes_instance, &stage.SystemShapes_referenceOrder)

	stage.ComputeInstancesNb()
	if stage.OnInitCommitCallback != nil {
		stage.OnInitCommitCallback.BeforeCommit(stage)
	}
	if stage.OnInitCommitFromBackCallback != nil {
		stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
	}

	// 1. Run all Before Commit hooks
	stage.StageCore.RunBeforeCommitHooks()

	stage.StageCore.EndSquash()

	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

// GongSquashSubStages clears history and references across coordinated sub-stages
func (stage *Stage) GongSquashSubStages(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
}

// GongSquashSubStage clears history and references on this stage as a sub-stage of a parent Squash
func (stage *Stage) GongSquashSubStage(visited map[any]bool) {
	if visited[stage] {
		return
	}
	stage.GongSquashSubStages(visited)
	stage.StageCore.SquashCore()
	// insertion point for clear references
	__gong__clearReferences(&stage.AllocatedResourceShapes_reference, &stage.AllocatedResourceShapes_instance, &stage.AllocatedResourceShapes_referenceOrder)

	__gong__clearReferences(&stage.AllocatedSystemShapes_reference, &stage.AllocatedSystemShapes_instance, &stage.AllocatedSystemShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlFlows_reference, &stage.ControlFlows_instance, &stage.ControlFlows_referenceOrder)

	__gong__clearReferences(&stage.ControlFlowShapes_reference, &stage.ControlFlowShapes_instance, &stage.ControlFlowShapes_referenceOrder)

	__gong__clearReferences(&stage.ControlPointShapes_reference, &stage.ControlPointShapes_instance, &stage.ControlPointShapes_referenceOrder)

	__gong__clearReferences(&stage.Datas_reference, &stage.Datas_instance, &stage.Datas_referenceOrder)

	__gong__clearReferences(&stage.DataFlows_reference, &stage.DataFlows_instance, &stage.DataFlows_referenceOrder)

	__gong__clearReferences(&stage.DataFlowShapes_reference, &stage.DataFlowShapes_instance, &stage.DataFlowShapes_referenceOrder)

	__gong__clearReferences(&stage.DataShapes_reference, &stage.DataShapes_instance, &stage.DataShapes_referenceOrder)

	__gong__clearReferences(&stage.DiagramLayerStates_reference, &stage.DiagramLayerStates_instance, &stage.DiagramLayerStates_referenceOrder)

	__gong__clearReferences(&stage.DiagramStructures_reference, &stage.DiagramStructures_instance, &stage.DiagramStructures_referenceOrder)

	__gong__clearReferences(&stage.ExternalPartShapes_reference, &stage.ExternalPartShapes_instance, &stage.ExternalPartShapes_referenceOrder)

	__gong__clearReferences(&stage.LayerDefinitions_reference, &stage.LayerDefinitions_instance, &stage.LayerDefinitions_referenceOrder)

	__gong__clearReferences(&stage.Librarys_reference, &stage.Librarys_instance, &stage.Librarys_referenceOrder)

	__gong__clearReferences(&stage.Notes_reference, &stage.Notes_instance, &stage.Notes_referenceOrder)

	__gong__clearReferences(&stage.NoteDataFlowShapes_reference, &stage.NoteDataFlowShapes_instance, &stage.NoteDataFlowShapes_referenceOrder)

	__gong__clearReferences(&stage.NotePartShapes_reference, &stage.NotePartShapes_instance, &stage.NotePartShapes_referenceOrder)

	__gong__clearReferences(&stage.NotePortShapes_reference, &stage.NotePortShapes_instance, &stage.NotePortShapes_referenceOrder)

	__gong__clearReferences(&stage.NoteShapes_reference, &stage.NoteShapes_instance, &stage.NoteShapes_referenceOrder)

	__gong__clearReferences(&stage.Parts_reference, &stage.Parts_instance, &stage.Parts_referenceOrder)

	__gong__clearReferences(&stage.PartAnchoredPaths_reference, &stage.PartAnchoredPaths_instance, &stage.PartAnchoredPaths_referenceOrder)

	__gong__clearReferences(&stage.PartShapes_reference, &stage.PartShapes_instance, &stage.PartShapes_referenceOrder)

	__gong__clearReferences(&stage.Ports_reference, &stage.Ports_instance, &stage.Ports_referenceOrder)

	__gong__clearReferences(&stage.PortShapes_reference, &stage.PortShapes_instance, &stage.PortShapes_referenceOrder)

	__gong__clearReferences(&stage.Protocols_reference, &stage.Protocols_instance, &stage.Protocols_referenceOrder)

	__gong__clearReferences(&stage.ProtocolLayers_reference, &stage.ProtocolLayers_instance, &stage.ProtocolLayers_referenceOrder)

	__gong__clearReferences(&stage.ProtocolLayerShapes_reference, &stage.ProtocolLayerShapes_instance, &stage.ProtocolLayerShapes_referenceOrder)

	__gong__clearReferences(&stage.ProtocolShapes_reference, &stage.ProtocolShapes_instance, &stage.ProtocolShapes_referenceOrder)

	__gong__clearReferences(&stage.Resources_reference, &stage.Resources_instance, &stage.Resources_referenceOrder)

	__gong__clearReferences(&stage.SemanticTags_reference, &stage.SemanticTags_instance, &stage.SemanticTags_referenceOrder)

	__gong__clearReferences(&stage.Systems_reference, &stage.Systems_instance, &stage.Systems_referenceOrder)

	__gong__clearReferences(&stage.SystemShapes_reference, &stage.SystemShapes_instance, &stage.SystemShapes_referenceOrder)

	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
	stage.StageCore.EndSquash()
}

// GongCompactForSquash compacts local instance orders and prunes unreferenced tombstones
func (stage *Stage) GongCompactForSquash(visited map[any]bool, keepExportIdents map[string]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.PruneKnownExports(keepExportIdents)
	// insertion point for compacting orders
	__gong__compactStructOrders(stage, stage.AllocatedResourceShapes, stage.AllocatedResourceShape_stagedOrder, stage.AllocatedResourceShape_orderStaged, &stage.AllocatedResourceShapeOrder, "structure", "AllocatedResourceShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.AllocatedSystemShapes, stage.AllocatedSystemShape_stagedOrder, stage.AllocatedSystemShape_orderStaged, &stage.AllocatedSystemShapeOrder, "structure", "AllocatedSystemShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ControlFlows, stage.ControlFlow_stagedOrder, stage.ControlFlow_orderStaged, &stage.ControlFlowOrder, "structure", "ControlFlow", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ControlFlowShapes, stage.ControlFlowShape_stagedOrder, stage.ControlFlowShape_orderStaged, &stage.ControlFlowShapeOrder, "structure", "ControlFlowShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, "structure", "ControlPointShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Datas, stage.Data_stagedOrder, stage.Data_orderStaged, &stage.DataOrder, "structure", "Data", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DataFlows, stage.DataFlow_stagedOrder, stage.DataFlow_orderStaged, &stage.DataFlowOrder, "structure", "DataFlow", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DataFlowShapes, stage.DataFlowShape_stagedOrder, stage.DataFlowShape_orderStaged, &stage.DataFlowShapeOrder, "structure", "DataFlowShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DataShapes, stage.DataShape_stagedOrder, stage.DataShape_orderStaged, &stage.DataShapeOrder, "structure", "DataShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramLayerStates, stage.DiagramLayerState_stagedOrder, stage.DiagramLayerState_orderStaged, &stage.DiagramLayerStateOrder, "structure", "DiagramLayerState", keepExportIdents)

	__gong__compactStructOrders(stage, stage.DiagramStructures, stage.DiagramStructure_stagedOrder, stage.DiagramStructure_orderStaged, &stage.DiagramStructureOrder, "structure", "DiagramStructure", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ExternalPartShapes, stage.ExternalPartShape_stagedOrder, stage.ExternalPartShape_orderStaged, &stage.ExternalPartShapeOrder, "structure", "ExternalPartShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.LayerDefinitions, stage.LayerDefinition_stagedOrder, stage.LayerDefinition_orderStaged, &stage.LayerDefinitionOrder, "structure", "LayerDefinition", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, "structure", "Library", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, "structure", "Note", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteDataFlowShapes, stage.NoteDataFlowShape_stagedOrder, stage.NoteDataFlowShape_orderStaged, &stage.NoteDataFlowShapeOrder, "structure", "NoteDataFlowShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NotePartShapes, stage.NotePartShape_stagedOrder, stage.NotePartShape_orderStaged, &stage.NotePartShapeOrder, "structure", "NotePartShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NotePortShapes, stage.NotePortShape_stagedOrder, stage.NotePortShape_orderStaged, &stage.NotePortShapeOrder, "structure", "NotePortShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, "structure", "NoteShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Parts, stage.Part_stagedOrder, stage.Part_orderStaged, &stage.PartOrder, "structure", "Part", keepExportIdents)

	__gong__compactStructOrders(stage, stage.PartAnchoredPaths, stage.PartAnchoredPath_stagedOrder, stage.PartAnchoredPath_orderStaged, &stage.PartAnchoredPathOrder, "structure", "PartAnchoredPath", keepExportIdents)

	__gong__compactStructOrders(stage, stage.PartShapes, stage.PartShape_stagedOrder, stage.PartShape_orderStaged, &stage.PartShapeOrder, "structure", "PartShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Ports, stage.Port_stagedOrder, stage.Port_orderStaged, &stage.PortOrder, "structure", "Port", keepExportIdents)

	__gong__compactStructOrders(stage, stage.PortShapes, stage.PortShape_stagedOrder, stage.PortShape_orderStaged, &stage.PortShapeOrder, "structure", "PortShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Protocols, stage.Protocol_stagedOrder, stage.Protocol_orderStaged, &stage.ProtocolOrder, "structure", "Protocol", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ProtocolLayers, stage.ProtocolLayer_stagedOrder, stage.ProtocolLayer_orderStaged, &stage.ProtocolLayerOrder, "structure", "ProtocolLayer", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ProtocolLayerShapes, stage.ProtocolLayerShape_stagedOrder, stage.ProtocolLayerShape_orderStaged, &stage.ProtocolLayerShapeOrder, "structure", "ProtocolLayerShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.ProtocolShapes, stage.ProtocolShape_stagedOrder, stage.ProtocolShape_orderStaged, &stage.ProtocolShapeOrder, "structure", "ProtocolShape", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Resources, stage.Resource_stagedOrder, stage.Resource_orderStaged, &stage.ResourceOrder, "structure", "Resource", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SemanticTags, stage.SemanticTag_stagedOrder, stage.SemanticTag_orderStaged, &stage.SemanticTagOrder, "structure", "SemanticTag", keepExportIdents)

	__gong__compactStructOrders(stage, stage.Systems, stage.System_stagedOrder, stage.System_orderStaged, &stage.SystemOrder, "structure", "System", keepExportIdents)

	__gong__compactStructOrders(stage, stage.SystemShapes, stage.SystemShape_stagedOrder, stage.SystemShape_orderStaged, &stage.SystemShapeOrder, "structure", "SystemShape", keepExportIdents)

	stage.ResetMapStrings()
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
}

// SyncReverseInterfaces wires reverse Multi-DSM interface fields on imported stage instances
func (stage *Stage) SyncReverseInterfaces() {
	stage.GongSyncReverseInterfacesOnce(make(map[any]bool))
}

func (stage *Stage) GongSyncReverseInterfacesOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
}

// recomputeOrders recomputes the next order for each struct
// this is necessary because the order might have been incremented
// during the commits that have been discarded
// insertion point for max order recomputation
func (stage *Stage) recomputeOrders() {
	// insertion point for max order recomputation
	stage.AllocatedResourceShapeOrder = __gong__recomputeOrder(stage, stage.AllocatedResourceShape_stagedOrder)

	stage.AllocatedSystemShapeOrder = __gong__recomputeOrder(stage, stage.AllocatedSystemShape_stagedOrder)

	stage.ControlFlowOrder = __gong__recomputeOrder(stage, stage.ControlFlow_stagedOrder)

	stage.ControlFlowShapeOrder = __gong__recomputeOrder(stage, stage.ControlFlowShape_stagedOrder)

	stage.ControlPointShapeOrder = __gong__recomputeOrder(stage, stage.ControlPointShape_stagedOrder)

	stage.DataOrder = __gong__recomputeOrder(stage, stage.Data_stagedOrder)

	stage.DataFlowOrder = __gong__recomputeOrder(stage, stage.DataFlow_stagedOrder)

	stage.DataFlowShapeOrder = __gong__recomputeOrder(stage, stage.DataFlowShape_stagedOrder)

	stage.DataShapeOrder = __gong__recomputeOrder(stage, stage.DataShape_stagedOrder)

	stage.DiagramLayerStateOrder = __gong__recomputeOrder(stage, stage.DiagramLayerState_stagedOrder)

	stage.DiagramStructureOrder = __gong__recomputeOrder(stage, stage.DiagramStructure_stagedOrder)

	stage.ExternalPartShapeOrder = __gong__recomputeOrder(stage, stage.ExternalPartShape_stagedOrder)

	stage.LayerDefinitionOrder = __gong__recomputeOrder(stage, stage.LayerDefinition_stagedOrder)

	stage.LibraryOrder = __gong__recomputeOrder(stage, stage.Library_stagedOrder)

	stage.NoteOrder = __gong__recomputeOrder(stage, stage.Note_stagedOrder)

	stage.NoteDataFlowShapeOrder = __gong__recomputeOrder(stage, stage.NoteDataFlowShape_stagedOrder)

	stage.NotePartShapeOrder = __gong__recomputeOrder(stage, stage.NotePartShape_stagedOrder)

	stage.NotePortShapeOrder = __gong__recomputeOrder(stage, stage.NotePortShape_stagedOrder)

	stage.NoteShapeOrder = __gong__recomputeOrder(stage, stage.NoteShape_stagedOrder)

	stage.PartOrder = __gong__recomputeOrder(stage, stage.Part_stagedOrder)

	stage.PartAnchoredPathOrder = __gong__recomputeOrder(stage, stage.PartAnchoredPath_stagedOrder)

	stage.PartShapeOrder = __gong__recomputeOrder(stage, stage.PartShape_stagedOrder)

	stage.PortOrder = __gong__recomputeOrder(stage, stage.Port_stagedOrder)

	stage.PortShapeOrder = __gong__recomputeOrder(stage, stage.PortShape_stagedOrder)

	stage.ProtocolOrder = __gong__recomputeOrder(stage, stage.Protocol_stagedOrder)

	stage.ProtocolLayerOrder = __gong__recomputeOrder(stage, stage.ProtocolLayer_stagedOrder)

	stage.ProtocolLayerShapeOrder = __gong__recomputeOrder(stage, stage.ProtocolLayerShape_stagedOrder)

	stage.ProtocolShapeOrder = __gong__recomputeOrder(stage, stage.ProtocolShape_stagedOrder)

	stage.ResourceOrder = __gong__recomputeOrder(stage, stage.Resource_stagedOrder)

	stage.SemanticTagOrder = __gong__recomputeOrder(stage, stage.SemanticTag_stagedOrder)

	stage.SystemOrder = __gong__recomputeOrder(stage, stage.System_stagedOrder)

	stage.SystemShapeOrder = __gong__recomputeOrder(stage, stage.SystemShape_stagedOrder)

	// end of insertion point for max order recomputation
}

func (stage *Stage) SetProbeIF(probeIF GongProbeIF) {
	stage.probeIF = probeIF
}

func (stage *Stage) GetProbeIF() GongProbeIF {
	if stage.probeIF == nil {
		return nil
	}

	return stage.probeIF
}

// insertion point for stage ops
func (*AllocatedResourceShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AllocatedResourceShapes, stage.AllocatedResourceShape_stagedOrder)
}

func (*AllocatedResourceShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AllocatedResourceShape_orderStaged[order]
}

func (*AllocatedResourceShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AllocatedResourceShapes_mapString
}

func (*AllocatedResourceShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.AllocatedResourceShapes
}

func (*AllocatedResourceShape) GongNewInstance() any {
	return new(AllocatedResourceShape)
}

func (*AllocatedSystemShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.AllocatedSystemShapes, stage.AllocatedSystemShape_stagedOrder)
}

func (*AllocatedSystemShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.AllocatedSystemShape_orderStaged[order]
}

func (*AllocatedSystemShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.AllocatedSystemShapes_mapString
}

func (*AllocatedSystemShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.AllocatedSystemShapes
}

func (*AllocatedSystemShape) GongNewInstance() any {
	return new(AllocatedSystemShape)
}

func (*ControlFlow) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ControlFlows, stage.ControlFlow_stagedOrder)
}

func (*ControlFlow) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ControlFlow_orderStaged[order]
}

func (*ControlFlow) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ControlFlows_mapString
}

func (*ControlFlow) GongGetInstancesSet(stage *Stage) any {
	return &stage.ControlFlows
}

func (*ControlFlow) GongNewInstance() any {
	return new(ControlFlow)
}

func (*ControlFlowShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ControlFlowShapes, stage.ControlFlowShape_stagedOrder)
}

func (*ControlFlowShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ControlFlowShape_orderStaged[order]
}

func (*ControlFlowShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ControlFlowShapes_mapString
}

func (*ControlFlowShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ControlFlowShapes
}

func (*ControlFlowShape) GongNewInstance() any {
	return new(ControlFlowShape)
}

func (*ControlPointShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder)
}

func (*ControlPointShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ControlPointShape_orderStaged[order]
}

func (*ControlPointShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ControlPointShapes_mapString
}

func (*ControlPointShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ControlPointShapes
}

func (*ControlPointShape) GongNewInstance() any {
	return new(ControlPointShape)
}

func (*Data) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Datas, stage.Data_stagedOrder)
}

func (*Data) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Data_orderStaged[order]
}

func (*Data) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Datas_mapString
}

func (*Data) GongGetInstancesSet(stage *Stage) any {
	return &stage.Datas
}

func (*Data) GongNewInstance() any {
	return new(Data)
}

func (*DataFlow) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DataFlows, stage.DataFlow_stagedOrder)
}

func (*DataFlow) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DataFlow_orderStaged[order]
}

func (*DataFlow) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DataFlows_mapString
}

func (*DataFlow) GongGetInstancesSet(stage *Stage) any {
	return &stage.DataFlows
}

func (*DataFlow) GongNewInstance() any {
	return new(DataFlow)
}

func (*DataFlowShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DataFlowShapes, stage.DataFlowShape_stagedOrder)
}

func (*DataFlowShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DataFlowShape_orderStaged[order]
}

func (*DataFlowShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DataFlowShapes_mapString
}

func (*DataFlowShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DataFlowShapes
}

func (*DataFlowShape) GongNewInstance() any {
	return new(DataFlowShape)
}

func (*DataShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DataShapes, stage.DataShape_stagedOrder)
}

func (*DataShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DataShape_orderStaged[order]
}

func (*DataShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DataShapes_mapString
}

func (*DataShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.DataShapes
}

func (*DataShape) GongNewInstance() any {
	return new(DataShape)
}

func (*DiagramLayerState) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramLayerStates, stage.DiagramLayerState_stagedOrder)
}

func (*DiagramLayerState) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramLayerState_orderStaged[order]
}

func (*DiagramLayerState) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramLayerStates_mapString
}

func (*DiagramLayerState) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramLayerStates
}

func (*DiagramLayerState) GongNewInstance() any {
	return new(DiagramLayerState)
}

func (*DiagramStructure) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.DiagramStructures, stage.DiagramStructure_stagedOrder)
}

func (*DiagramStructure) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.DiagramStructure_orderStaged[order]
}

func (*DiagramStructure) GongGetInstancesMapByName(stage *Stage) any {
	return stage.DiagramStructures_mapString
}

func (*DiagramStructure) GongGetInstancesSet(stage *Stage) any {
	return &stage.DiagramStructures
}

func (*DiagramStructure) GongNewInstance() any {
	return new(DiagramStructure)
}

func (*ExternalPartShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ExternalPartShapes, stage.ExternalPartShape_stagedOrder)
}

func (*ExternalPartShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ExternalPartShape_orderStaged[order]
}

func (*ExternalPartShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ExternalPartShapes_mapString
}

func (*ExternalPartShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ExternalPartShapes
}

func (*ExternalPartShape) GongNewInstance() any {
	return new(ExternalPartShape)
}

func (*LayerDefinition) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.LayerDefinitions, stage.LayerDefinition_stagedOrder)
}

func (*LayerDefinition) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.LayerDefinition_orderStaged[order]
}

func (*LayerDefinition) GongGetInstancesMapByName(stage *Stage) any {
	return stage.LayerDefinitions_mapString
}

func (*LayerDefinition) GongGetInstancesSet(stage *Stage) any {
	return &stage.LayerDefinitions
}

func (*LayerDefinition) GongNewInstance() any {
	return new(LayerDefinition)
}

func (*Library) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Librarys, stage.Library_stagedOrder)
}

func (*Library) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Library_orderStaged[order]
}

func (*Library) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Librarys_mapString
}

func (*Library) GongGetInstancesSet(stage *Stage) any {
	return &stage.Librarys
}

func (*Library) GongNewInstance() any {
	return new(Library)
}

func (*Note) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Notes, stage.Note_stagedOrder)
}

func (*Note) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Note_orderStaged[order]
}

func (*Note) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Notes_mapString
}

func (*Note) GongGetInstancesSet(stage *Stage) any {
	return &stage.Notes
}

func (*Note) GongNewInstance() any {
	return new(Note)
}

func (*NoteDataFlowShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteDataFlowShapes, stage.NoteDataFlowShape_stagedOrder)
}

func (*NoteDataFlowShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteDataFlowShape_orderStaged[order]
}

func (*NoteDataFlowShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteDataFlowShapes_mapString
}

func (*NoteDataFlowShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteDataFlowShapes
}

func (*NoteDataFlowShape) GongNewInstance() any {
	return new(NoteDataFlowShape)
}

func (*NotePartShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NotePartShapes, stage.NotePartShape_stagedOrder)
}

func (*NotePartShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NotePartShape_orderStaged[order]
}

func (*NotePartShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NotePartShapes_mapString
}

func (*NotePartShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NotePartShapes
}

func (*NotePartShape) GongNewInstance() any {
	return new(NotePartShape)
}

func (*NotePortShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NotePortShapes, stage.NotePortShape_stagedOrder)
}

func (*NotePortShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NotePortShape_orderStaged[order]
}

func (*NotePortShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NotePortShapes_mapString
}

func (*NotePortShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NotePortShapes
}

func (*NotePortShape) GongNewInstance() any {
	return new(NotePortShape)
}

func (*NoteShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.NoteShapes, stage.NoteShape_stagedOrder)
}

func (*NoteShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.NoteShape_orderStaged[order]
}

func (*NoteShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.NoteShapes_mapString
}

func (*NoteShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.NoteShapes
}

func (*NoteShape) GongNewInstance() any {
	return new(NoteShape)
}

func (*Part) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Parts, stage.Part_stagedOrder)
}

func (*Part) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Part_orderStaged[order]
}

func (*Part) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Parts_mapString
}

func (*Part) GongGetInstancesSet(stage *Stage) any {
	return &stage.Parts
}

func (*Part) GongNewInstance() any {
	return new(Part)
}

func (*PartAnchoredPath) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.PartAnchoredPaths, stage.PartAnchoredPath_stagedOrder)
}

func (*PartAnchoredPath) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.PartAnchoredPath_orderStaged[order]
}

func (*PartAnchoredPath) GongGetInstancesMapByName(stage *Stage) any {
	return stage.PartAnchoredPaths_mapString
}

func (*PartAnchoredPath) GongGetInstancesSet(stage *Stage) any {
	return &stage.PartAnchoredPaths
}

func (*PartAnchoredPath) GongNewInstance() any {
	return new(PartAnchoredPath)
}

func (*PartShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.PartShapes, stage.PartShape_stagedOrder)
}

func (*PartShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.PartShape_orderStaged[order]
}

func (*PartShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.PartShapes_mapString
}

func (*PartShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.PartShapes
}

func (*PartShape) GongNewInstance() any {
	return new(PartShape)
}

func (*Port) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Ports, stage.Port_stagedOrder)
}

func (*Port) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Port_orderStaged[order]
}

func (*Port) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Ports_mapString
}

func (*Port) GongGetInstancesSet(stage *Stage) any {
	return &stage.Ports
}

func (*Port) GongNewInstance() any {
	return new(Port)
}

func (*PortShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.PortShapes, stage.PortShape_stagedOrder)
}

func (*PortShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.PortShape_orderStaged[order]
}

func (*PortShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.PortShapes_mapString
}

func (*PortShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.PortShapes
}

func (*PortShape) GongNewInstance() any {
	return new(PortShape)
}

func (*Protocol) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Protocols, stage.Protocol_stagedOrder)
}

func (*Protocol) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Protocol_orderStaged[order]
}

func (*Protocol) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Protocols_mapString
}

func (*Protocol) GongGetInstancesSet(stage *Stage) any {
	return &stage.Protocols
}

func (*Protocol) GongNewInstance() any {
	return new(Protocol)
}

func (*ProtocolLayer) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ProtocolLayers, stage.ProtocolLayer_stagedOrder)
}

func (*ProtocolLayer) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ProtocolLayer_orderStaged[order]
}

func (*ProtocolLayer) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ProtocolLayers_mapString
}

func (*ProtocolLayer) GongGetInstancesSet(stage *Stage) any {
	return &stage.ProtocolLayers
}

func (*ProtocolLayer) GongNewInstance() any {
	return new(ProtocolLayer)
}

func (*ProtocolLayerShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ProtocolLayerShapes, stage.ProtocolLayerShape_stagedOrder)
}

func (*ProtocolLayerShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ProtocolLayerShape_orderStaged[order]
}

func (*ProtocolLayerShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ProtocolLayerShapes_mapString
}

func (*ProtocolLayerShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ProtocolLayerShapes
}

func (*ProtocolLayerShape) GongNewInstance() any {
	return new(ProtocolLayerShape)
}

func (*ProtocolShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.ProtocolShapes, stage.ProtocolShape_stagedOrder)
}

func (*ProtocolShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.ProtocolShape_orderStaged[order]
}

func (*ProtocolShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.ProtocolShapes_mapString
}

func (*ProtocolShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.ProtocolShapes
}

func (*ProtocolShape) GongNewInstance() any {
	return new(ProtocolShape)
}

func (*Resource) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Resources, stage.Resource_stagedOrder)
}

func (*Resource) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.Resource_orderStaged[order]
}

func (*Resource) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Resources_mapString
}

func (*Resource) GongGetInstancesSet(stage *Stage) any {
	return &stage.Resources
}

func (*Resource) GongNewInstance() any {
	return new(Resource)
}

func (*SemanticTag) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SemanticTags, stage.SemanticTag_stagedOrder)
}

func (*SemanticTag) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SemanticTag_orderStaged[order]
}

func (*SemanticTag) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SemanticTags_mapString
}

func (*SemanticTag) GongGetInstancesSet(stage *Stage) any {
	return &stage.SemanticTags
}

func (*SemanticTag) GongNewInstance() any {
	return new(SemanticTag)
}

func (*System) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.Systems, stage.System_stagedOrder)
}

func (*System) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.System_orderStaged[order]
}

func (*System) GongGetInstancesMapByName(stage *Stage) any {
	return stage.Systems_mapString
}

func (*System) GongGetInstancesSet(stage *Stage) any {
	return &stage.Systems
}

func (*System) GongNewInstance() any {
	return new(System)
}

func (*SystemShape) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.SystemShapes, stage.SystemShape_stagedOrder)
}

func (*SystemShape) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.SystemShape_orderStaged[order]
}

func (*SystemShape) GongGetInstancesMapByName(stage *Stage) any {
	return stage.SystemShapes_mapString
}

func (*SystemShape) GongGetInstancesSet(stage *Stage) any {
	return &stage.SystemShapes
}

func (*SystemShape) GongNewInstance() any {
	return new(SystemShape)
}


// GetInstancesByOrder is the Stage method returning a slice of generic pointers to gongstructs
// ordered by their order in the stage.
func (stage *Stage) GetInstancesByOrder[T GongstructPtr]() (res []T) {
	if stage == nil {
		return nil
	}
	var t T
	return t.GongGetInstancesByOrder(stage).([]T)
}

func __gong__getStructInstancesByOrder[T GongstructPtr](set map[T]struct{}, order map[T]uint) (res []T) {
	orderedSet := []T{}
	for instance := range set {
		orderedSet = append(orderedSet, instance)
	}
	sort.Slice(orderedSet[:], func(i, j int) bool {
		instancei := orderedSet[i]
		instancej := orderedSet[j]
		i_order, oki := order[instancei]
		j_order, okj := order[instancej]
		if !oki || !okj {
			log.Fatalf("getStructInstancesByOrder: pointer not found")
		}
		return i_order < j_order
	})

	res = append(res, orderedSet...)

	return
}

func __gong__castSlice[T any, S any](s []S) []T {
	res := make([]T, len(s))
	for i, v := range s {
		res[i] = any(v).(T)
	}
	return res
}

func __gong__stage[T comparable](
	instances map[T]struct{},
	stagedOrder map[T]uint,
	orderStaged map[uint]T,
	order *uint,
	mapString map[string]T,
	instance T,
	name string,
) {
	if _, ok := instances[instance]; !ok {
		instances[instance] = struct{}{}
		stagedOrder[instance] = *order
		orderStaged[*order] = instance
		*order++
	}
	mapString[name] = instance
}

func __gong__stagePreserveOrder[T comparable](
	instances map[T]struct{},
	stagedOrder map[T]uint,
	orderStaged map[uint]T,
	currentOrder *uint,
	mapString map[string]T,
	instance T,
	order uint,
	name string,
) {
	if _, ok := instances[instance]; !ok {
		instances[instance] = struct{}{}
		if order > *currentOrder {
			*currentOrder = order
		}
		stagedOrder[instance] = order
		orderStaged[order] = instance
		*currentOrder++
	}
	mapString[name] = instance
}

func __gong__unstage[T comparable](
	instances map[T]struct{},
	mapString map[string]T,
	instance T,
	name string,
) {
	delete(instances, instance)
	delete(mapString, name)
}

func __gong__recomputeOrder[T comparable](stage *Stage, stagedOrder map[T]uint) uint {
	var maxOrder uint
	var found bool
	for inst, order := range stagedOrder {
		if stage != nil && stage.IsExternalInstance(inst) {
			continue
		}
		if !found || order > maxOrder {
			maxOrder = order
			found = true
		}
	}
	if found {
		return maxOrder + 1
	}
	return 0
}

// RecomputeOrders recomputes the next order counters for all GongStructs on stage
func (stage *Stage) RecomputeOrders() {
	stage.recomputeOrders()
}

func __gong__rebuildMapString[T interface {
	comparable
	GetName() string
}](staged map[T]struct{}, mapString *map[string]T) {
	*mapString = make(map[string]T, len(staged))
	for instance := range staged {
		(*mapString)[instance.GetName()] = instance
	}
}

func __gong__clearReferences[T comparable](ref *map[T]T, inst *map[T]T, refOrder *map[T]uint) {
	*ref = make(map[T]T)
	*inst = make(map[T]T)
	*refOrder = make(map[T]uint)
}

func __gong__compactStructOrders[T comparable](
	stage *Stage,
	instances map[T]struct{},
	stagedOrder map[T]uint,
	orderStaged map[uint]T,
	nextOrder *uint,
	dirAlias string,
	structName string,
	keepExportIdents map[string]bool,
) {
	ordered := make([]T, 0, len(instances))
	for inst := range instances {
		ordered = append(ordered, inst)
	}
	sort.Slice(ordered, func(i, j int) bool {
		return stagedOrder[ordered[i]] < stagedOrder[ordered[j]]
	})
	clear(stagedOrder)
	clear(orderStaged)
	usedOrders := make(map[uint]bool)

	defaultPrefix := "E__" + dirAlias + "__" + structName + "_"
	for _, inst := range ordered {
		if stage.IsExternalInstance(inst) {
			continue
		}
		if exp := stage.GetInstanceExportIdent(inst); exp != "" {
			if keepExportIdents != nil && keepExportIdents[exp] {
				if ord, err := gong_runtime.ExtractMiddleUint(exp); err == nil {
					stagedOrder[inst] = ord
					orderStaged[ord] = inst
					usedOrders[ord] = true
				}
				continue
			}
			if strings.HasPrefix(exp, defaultPrefix) {
				stage.SetInstanceExportIdent(inst, "")
			}
		}
	}

	var cursor uint
	for _, inst := range ordered {
		if stage.IsExternalInstance(inst) {
			continue
		}
		if _, already := stagedOrder[inst]; already {
			continue
		}
		for usedOrders[cursor] {
			cursor++
		}
		stagedOrder[inst] = cursor
		orderStaged[cursor] = inst
		usedOrders[cursor] = true
		cursor++
	}

	var maxOrd uint
	var hasAny bool
	for _, ord := range stagedOrder {
		if !hasAny || ord > maxOrd {
			maxOrd = ord
			hasAny = true
		}
	}
	if hasAny {
		*nextOrder = maxOrd + 1
	} else {
		*nextOrder = 0
	}

	extCursor := *nextOrder + 1000000
	for _, inst := range ordered {
		if !stage.IsExternalInstance(inst) {
			continue
		}
		stagedOrder[inst] = extCursor
		orderStaged[extCursor] = inst
		extCursor++
	}
}

// HasLocalInstances reports whether stage contains at least one non-external staged instance
func (stage *Stage) HasLocalInstances() bool {
	for _, inst := range stage.GetInstances() {
		if !stage.IsExternalInstance(inst) {
			return true
		}
	}
	return false
}

func __gong__resetStageType[T comparable](staged *map[T]struct{}, mapString *map[string]T, stagedOrder *map[T]uint, order *uint) {
	*staged = make(map[T]struct{})
	*mapString = make(map[string]T)
	*stagedOrder = make(map[T]uint)
	*order = 0
}

func (stage *Stage) GetType() string {
	return "github.com/fullstack-lang/gong/dsm/structure/go/models"
}

type GONG__Identifier struct {
	Ident string
	Type  GONG__ExpressionType
}

type GongOnInitCommitInterface interface {
	BeforeCommit(stage *Stage)
}

type OnInitCommitInterface = GongOnInitCommitInterface

// GongOnAfterCreateInterface callback when an instance is updated from the front
type GongOnAfterCreateInterface[Type Gongstruct] interface {
	OnAfterCreate(stage *Stage,
		instance *Type)
}

type OnAfterCreateInterface[Type Gongstruct] = GongOnAfterCreateInterface[Type]

// GongOnAfterUpdateInterface callback when an instance is updated from the front
type GongOnAfterUpdateInterface[Type Gongstruct] interface {
	OnAfterUpdate(stage *Stage, old, new *Type)
}

type OnAfterUpdateInterface[Type Gongstruct] = GongOnAfterUpdateInterface[Type]

// GongOnAfterDeleteInterface callback when an instance is updated from the front
type GongOnAfterDeleteInterface[Type Gongstruct] interface {
	OnAfterDelete(stage *Stage,
		staged, front *Type)
}

type OnAfterDeleteInterface[Type Gongstruct] = GongOnAfterDeleteInterface[Type]

type GongBackRepoInterface interface {
	Commit(stage *Stage)
	Checkout(stage *Stage)
	Backup(stage *Stage, dirPath string)
	Restore(stage *Stage, dirPath string)
	BackupXL(stage *Stage, dirPath string)
	RestoreXL(stage *Stage, dirPath string)
	GetLastCommitFromBackNb() uint
	GetLastPushFromFrontNb() uint
}

type BackRepoInterface = GongBackRepoInterface

func NewStage(name string) (stage *Stage) {
	stage = &Stage{ // insertion point for array initiatialisation
		AllocatedResourceShapes:           make(map[*AllocatedResourceShape]struct{}),
		AllocatedResourceShapes_mapString: make(map[string]*AllocatedResourceShape),

		AllocatedSystemShapes:           make(map[*AllocatedSystemShape]struct{}),
		AllocatedSystemShapes_mapString: make(map[string]*AllocatedSystemShape),

		ControlFlows:           make(map[*ControlFlow]struct{}),
		ControlFlows_mapString: make(map[string]*ControlFlow),

		ControlFlowShapes:           make(map[*ControlFlowShape]struct{}),
		ControlFlowShapes_mapString: make(map[string]*ControlFlowShape),

		ControlPointShapes:           make(map[*ControlPointShape]struct{}),
		ControlPointShapes_mapString: make(map[string]*ControlPointShape),

		Datas:           make(map[*Data]struct{}),
		Datas_mapString: make(map[string]*Data),

		DataFlows:           make(map[*DataFlow]struct{}),
		DataFlows_mapString: make(map[string]*DataFlow),

		DataFlowShapes:           make(map[*DataFlowShape]struct{}),
		DataFlowShapes_mapString: make(map[string]*DataFlowShape),

		DataShapes:           make(map[*DataShape]struct{}),
		DataShapes_mapString: make(map[string]*DataShape),

		DiagramLayerStates:           make(map[*DiagramLayerState]struct{}),
		DiagramLayerStates_mapString: make(map[string]*DiagramLayerState),

		DiagramStructures:           make(map[*DiagramStructure]struct{}),
		DiagramStructures_mapString: make(map[string]*DiagramStructure),

		ExternalPartShapes:           make(map[*ExternalPartShape]struct{}),
		ExternalPartShapes_mapString: make(map[string]*ExternalPartShape),

		LayerDefinitions:           make(map[*LayerDefinition]struct{}),
		LayerDefinitions_mapString: make(map[string]*LayerDefinition),

		Librarys:           make(map[*Library]struct{}),
		Librarys_mapString: make(map[string]*Library),

		Notes:           make(map[*Note]struct{}),
		Notes_mapString: make(map[string]*Note),

		NoteDataFlowShapes:           make(map[*NoteDataFlowShape]struct{}),
		NoteDataFlowShapes_mapString: make(map[string]*NoteDataFlowShape),

		NotePartShapes:           make(map[*NotePartShape]struct{}),
		NotePartShapes_mapString: make(map[string]*NotePartShape),

		NotePortShapes:           make(map[*NotePortShape]struct{}),
		NotePortShapes_mapString: make(map[string]*NotePortShape),

		NoteShapes:           make(map[*NoteShape]struct{}),
		NoteShapes_mapString: make(map[string]*NoteShape),

		Parts:           make(map[*Part]struct{}),
		Parts_mapString: make(map[string]*Part),

		PartAnchoredPaths:           make(map[*PartAnchoredPath]struct{}),
		PartAnchoredPaths_mapString: make(map[string]*PartAnchoredPath),

		PartShapes:           make(map[*PartShape]struct{}),
		PartShapes_mapString: make(map[string]*PartShape),

		Ports:           make(map[*Port]struct{}),
		Ports_mapString: make(map[string]*Port),

		PortShapes:           make(map[*PortShape]struct{}),
		PortShapes_mapString: make(map[string]*PortShape),

		Protocols:           make(map[*Protocol]struct{}),
		Protocols_mapString: make(map[string]*Protocol),

		ProtocolLayers:           make(map[*ProtocolLayer]struct{}),
		ProtocolLayers_mapString: make(map[string]*ProtocolLayer),

		ProtocolLayerShapes:           make(map[*ProtocolLayerShape]struct{}),
		ProtocolLayerShapes_mapString: make(map[string]*ProtocolLayerShape),

		ProtocolShapes:           make(map[*ProtocolShape]struct{}),
		ProtocolShapes_mapString: make(map[string]*ProtocolShape),

		Resources:           make(map[*Resource]struct{}),
		Resources_mapString: make(map[string]*Resource),

		SemanticTags:           make(map[*SemanticTag]struct{}),
		SemanticTags_mapString: make(map[string]*SemanticTag),

		Systems:           make(map[*System]struct{}),
		Systems_mapString: make(map[string]*System),

		SystemShapes:           make(map[*SystemShape]struct{}),
		SystemShapes_mapString: make(map[string]*SystemShape),

		// end of insertion point
		Map_GongStructName_InstancesNb: make(map[string]int),

		// to be removed after fix of [issue](https://github.com/golang/go/issues/57559)
		Map_DocLink_Renaming: make(map[string]GONG__Identifier),
		// the to be removed stops here

		// insertion point for order map initialisations
		AllocatedResourceShape_stagedOrder: make(map[*AllocatedResourceShape]uint),
		AllocatedResourceShape_orderStaged: make(map[uint]*AllocatedResourceShape),
		AllocatedResourceShapes_reference:  make(map[*AllocatedResourceShape]*AllocatedResourceShape),

		AllocatedSystemShape_stagedOrder: make(map[*AllocatedSystemShape]uint),
		AllocatedSystemShape_orderStaged: make(map[uint]*AllocatedSystemShape),
		AllocatedSystemShapes_reference:  make(map[*AllocatedSystemShape]*AllocatedSystemShape),

		ControlFlow_stagedOrder: make(map[*ControlFlow]uint),
		ControlFlow_orderStaged: make(map[uint]*ControlFlow),
		ControlFlows_reference:  make(map[*ControlFlow]*ControlFlow),

		ControlFlowShape_stagedOrder: make(map[*ControlFlowShape]uint),
		ControlFlowShape_orderStaged: make(map[uint]*ControlFlowShape),
		ControlFlowShapes_reference:  make(map[*ControlFlowShape]*ControlFlowShape),

		ControlPointShape_stagedOrder: make(map[*ControlPointShape]uint),
		ControlPointShape_orderStaged: make(map[uint]*ControlPointShape),
		ControlPointShapes_reference:  make(map[*ControlPointShape]*ControlPointShape),

		Data_stagedOrder: make(map[*Data]uint),
		Data_orderStaged: make(map[uint]*Data),
		Datas_reference:  make(map[*Data]*Data),

		DataFlow_stagedOrder: make(map[*DataFlow]uint),
		DataFlow_orderStaged: make(map[uint]*DataFlow),
		DataFlows_reference:  make(map[*DataFlow]*DataFlow),

		DataFlowShape_stagedOrder: make(map[*DataFlowShape]uint),
		DataFlowShape_orderStaged: make(map[uint]*DataFlowShape),
		DataFlowShapes_reference:  make(map[*DataFlowShape]*DataFlowShape),

		DataShape_stagedOrder: make(map[*DataShape]uint),
		DataShape_orderStaged: make(map[uint]*DataShape),
		DataShapes_reference:  make(map[*DataShape]*DataShape),

		DiagramLayerState_stagedOrder: make(map[*DiagramLayerState]uint),
		DiagramLayerState_orderStaged: make(map[uint]*DiagramLayerState),
		DiagramLayerStates_reference:  make(map[*DiagramLayerState]*DiagramLayerState),

		DiagramStructure_stagedOrder: make(map[*DiagramStructure]uint),
		DiagramStructure_orderStaged: make(map[uint]*DiagramStructure),
		DiagramStructures_reference:  make(map[*DiagramStructure]*DiagramStructure),

		ExternalPartShape_stagedOrder: make(map[*ExternalPartShape]uint),
		ExternalPartShape_orderStaged: make(map[uint]*ExternalPartShape),
		ExternalPartShapes_reference:  make(map[*ExternalPartShape]*ExternalPartShape),

		LayerDefinition_stagedOrder: make(map[*LayerDefinition]uint),
		LayerDefinition_orderStaged: make(map[uint]*LayerDefinition),
		LayerDefinitions_reference:  make(map[*LayerDefinition]*LayerDefinition),

		Library_stagedOrder: make(map[*Library]uint),
		Library_orderStaged: make(map[uint]*Library),
		Librarys_reference:  make(map[*Library]*Library),

		Note_stagedOrder: make(map[*Note]uint),
		Note_orderStaged: make(map[uint]*Note),
		Notes_reference:  make(map[*Note]*Note),

		NoteDataFlowShape_stagedOrder: make(map[*NoteDataFlowShape]uint),
		NoteDataFlowShape_orderStaged: make(map[uint]*NoteDataFlowShape),
		NoteDataFlowShapes_reference:  make(map[*NoteDataFlowShape]*NoteDataFlowShape),

		NotePartShape_stagedOrder: make(map[*NotePartShape]uint),
		NotePartShape_orderStaged: make(map[uint]*NotePartShape),
		NotePartShapes_reference:  make(map[*NotePartShape]*NotePartShape),

		NotePortShape_stagedOrder: make(map[*NotePortShape]uint),
		NotePortShape_orderStaged: make(map[uint]*NotePortShape),
		NotePortShapes_reference:  make(map[*NotePortShape]*NotePortShape),

		NoteShape_stagedOrder: make(map[*NoteShape]uint),
		NoteShape_orderStaged: make(map[uint]*NoteShape),
		NoteShapes_reference:  make(map[*NoteShape]*NoteShape),

		Part_stagedOrder: make(map[*Part]uint),
		Part_orderStaged: make(map[uint]*Part),
		Parts_reference:  make(map[*Part]*Part),

		PartAnchoredPath_stagedOrder: make(map[*PartAnchoredPath]uint),
		PartAnchoredPath_orderStaged: make(map[uint]*PartAnchoredPath),
		PartAnchoredPaths_reference:  make(map[*PartAnchoredPath]*PartAnchoredPath),

		PartShape_stagedOrder: make(map[*PartShape]uint),
		PartShape_orderStaged: make(map[uint]*PartShape),
		PartShapes_reference:  make(map[*PartShape]*PartShape),

		Port_stagedOrder: make(map[*Port]uint),
		Port_orderStaged: make(map[uint]*Port),
		Ports_reference:  make(map[*Port]*Port),

		PortShape_stagedOrder: make(map[*PortShape]uint),
		PortShape_orderStaged: make(map[uint]*PortShape),
		PortShapes_reference:  make(map[*PortShape]*PortShape),

		Protocol_stagedOrder: make(map[*Protocol]uint),
		Protocol_orderStaged: make(map[uint]*Protocol),
		Protocols_reference:  make(map[*Protocol]*Protocol),

		ProtocolLayer_stagedOrder: make(map[*ProtocolLayer]uint),
		ProtocolLayer_orderStaged: make(map[uint]*ProtocolLayer),
		ProtocolLayers_reference:  make(map[*ProtocolLayer]*ProtocolLayer),

		ProtocolLayerShape_stagedOrder: make(map[*ProtocolLayerShape]uint),
		ProtocolLayerShape_orderStaged: make(map[uint]*ProtocolLayerShape),
		ProtocolLayerShapes_reference:  make(map[*ProtocolLayerShape]*ProtocolLayerShape),

		ProtocolShape_stagedOrder: make(map[*ProtocolShape]uint),
		ProtocolShape_orderStaged: make(map[uint]*ProtocolShape),
		ProtocolShapes_reference:  make(map[*ProtocolShape]*ProtocolShape),

		Resource_stagedOrder: make(map[*Resource]uint),
		Resource_orderStaged: make(map[uint]*Resource),
		Resources_reference:  make(map[*Resource]*Resource),

		SemanticTag_stagedOrder: make(map[*SemanticTag]uint),
		SemanticTag_orderStaged: make(map[uint]*SemanticTag),
		SemanticTags_reference:  make(map[*SemanticTag]*SemanticTag),

		System_stagedOrder: make(map[*System]uint),
		System_orderStaged: make(map[uint]*System),
		Systems_reference:  make(map[*System]*System),

		SystemShape_stagedOrder: make(map[*SystemShape]uint),
		SystemShape_orderStaged: make(map[uint]*SystemShape),
		SystemShapes_reference:  make(map[*SystemShape]*SystemShape),

		// end of insertion point
		GongUnmarshallers: map[string]GongModelUnmarshaller{ // insertion point for unmarshallers
			"AllocatedResourceShape": &AllocatedResourceShapeUnmarshaller{},

			"AllocatedSystemShape": &AllocatedSystemShapeUnmarshaller{},

			"ControlFlow": &ControlFlowUnmarshaller{},

			"ControlFlowShape": &ControlFlowShapeUnmarshaller{},

			"ControlPointShape": &ControlPointShapeUnmarshaller{},

			"Data": &DataUnmarshaller{},

			"DataFlow": &DataFlowUnmarshaller{},

			"DataFlowShape": &DataFlowShapeUnmarshaller{},

			"DataShape": &DataShapeUnmarshaller{},

			"DiagramLayerState": &DiagramLayerStateUnmarshaller{},

			"DiagramStructure": &DiagramStructureUnmarshaller{},

			"ExternalPartShape": &ExternalPartShapeUnmarshaller{},

			"LayerDefinition": &LayerDefinitionUnmarshaller{},

			"Library": &LibraryUnmarshaller{},

			"Note": &NoteUnmarshaller{},

			"NoteDataFlowShape": &NoteDataFlowShapeUnmarshaller{},

			"NotePartShape": &NotePartShapeUnmarshaller{},

			"NotePortShape": &NotePortShapeUnmarshaller{},

			"NoteShape": &NoteShapeUnmarshaller{},

			"Part": &PartUnmarshaller{},

			"PartAnchoredPath": &PartAnchoredPathUnmarshaller{},

			"PartShape": &PartShapeUnmarshaller{},

			"Port": &PortUnmarshaller{},

			"PortShape": &PortShapeUnmarshaller{},

			"Protocol": &ProtocolUnmarshaller{},

			"ProtocolLayer": &ProtocolLayerUnmarshaller{},

			"ProtocolLayerShape": &ProtocolLayerShapeUnmarshaller{},

			"ProtocolShape": &ProtocolShapeUnmarshaller{},

			"Resource": &ResourceUnmarshaller{},

			"SemanticTag": &SemanticTagUnmarshaller{},

			"System": &SystemUnmarshaller{},

			"SystemShape": &SystemShapeUnmarshaller{},

			// end of insertion point
		},
	}
	stage.StageCore.SetName(name)
	stage.StageCore.SetNavigationMode(GongNavigationModeNormal)

	return
}

// GetOrder is the Stage method returning the order of a gongstruct instance.
func (stage *Stage) GetOrder(instance GongstructIF) uint {
	if instance != nil {
		return instance.GongGetOrder(stage)
	}
	return 0
}

// GetInstanceFromOrder is the Stage method returning a gongstruct instance from its order.
func (stage *Stage) GetInstanceFromOrder[Type GongstructPtr](order uint) (res Type) {
	if stage == nil {
		return
	}
	var t Type
	val := t.GongGetInstanceFromOrder(stage, order)
	if val != nil {
		res = val.(Type)
	}
	return
}

func (stage *Stage) CommitWithSuspendedCallbacks() {
	tmp := stage.OnInitCommitFromBackCallback
	stage.OnInitCommitFromBackCallback = nil
	tmp2 := stage.StageCore.GetBeforeCommitHooks()
	stage.StageCore.ClearBeforeCommitHooks()
	tmp3 := stage.StageCore.GetAfterCommitHooks()
	stage.StageCore.ClearAfterCommitHooks()
	stage.GongCommitOnce(make(map[any]bool))
	stage.OnInitCommitFromBackCallback = tmp
	stage.StageCore.SetBeforeCommitHooks(tmp2)
	stage.StageCore.SetAfterCommitHooks(tmp3)
}

func (stage *Stage) Commit() {
	stage.GongCommitOnce(make(map[any]bool))
	stage.GongAfterCommitOnce(make(map[any]bool))
}

func (stage *Stage) GongCommitOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.SyncReverseInterfaces()
	stage.ComputeReverseMaps()

	if stage.OnInitCommitCallback != nil {
		stage.OnInitCommitCallback.BeforeCommit(stage)
	}
	if stage.OnInitCommitFromBackCallback != nil {
		stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
	}

	// 1. Run all Before Commit hooks
	stage.StageCore.RunBeforeCommitHooks()
	stage.SyncReverseInterfaces()

	if stage.BackRepo != nil {
		stage.BackRepo.Commit(stage)
	}
	stage.ComputeInstancesNb()

	// if a commit is applied when in navigation mode
	// this will reset the commits behind and swith the
	// naviagation
	if stage.IsInDeltaMode() && stage.GetNavigationMode() == GongNavigationModeNavigating && stage.GetCommitsBehind() > 0 {
		stage.ResetHard()
	}

	if stage.IsInDeltaMode() {
		stage.ComputeForwardAndBackwardCommits()
		stage.ComputeReferenceAndOrders()
		if stage.probeIF != nil {
			stage.probeIF.RefreshNavigationTree()
		}
	}
}

func (stage *Stage) GongAfterCommitOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	// 2. Run all After Commit hooks
	stage.StageCore.RunAfterCommitHooks()
}

func (stage *Stage) ComputeInstancesNb() {
	// insertion point for computing the map of number of instances per gongstruct
	stage.Map_GongStructName_InstancesNb["AllocatedResourceShape"] = len(stage.AllocatedResourceShapes)
	stage.Map_GongStructName_InstancesNb["AllocatedSystemShape"] = len(stage.AllocatedSystemShapes)
	stage.Map_GongStructName_InstancesNb["ControlFlow"] = len(stage.ControlFlows)
	stage.Map_GongStructName_InstancesNb["ControlFlowShape"] = len(stage.ControlFlowShapes)
	stage.Map_GongStructName_InstancesNb["ControlPointShape"] = len(stage.ControlPointShapes)
	stage.Map_GongStructName_InstancesNb["Data"] = len(stage.Datas)
	stage.Map_GongStructName_InstancesNb["DataFlow"] = len(stage.DataFlows)
	stage.Map_GongStructName_InstancesNb["DataFlowShape"] = len(stage.DataFlowShapes)
	stage.Map_GongStructName_InstancesNb["DataShape"] = len(stage.DataShapes)
	stage.Map_GongStructName_InstancesNb["DiagramLayerState"] = len(stage.DiagramLayerStates)
	stage.Map_GongStructName_InstancesNb["DiagramStructure"] = len(stage.DiagramStructures)
	stage.Map_GongStructName_InstancesNb["ExternalPartShape"] = len(stage.ExternalPartShapes)
	stage.Map_GongStructName_InstancesNb["LayerDefinition"] = len(stage.LayerDefinitions)
	stage.Map_GongStructName_InstancesNb["Library"] = len(stage.Librarys)
	stage.Map_GongStructName_InstancesNb["Note"] = len(stage.Notes)
	stage.Map_GongStructName_InstancesNb["NoteDataFlowShape"] = len(stage.NoteDataFlowShapes)
	stage.Map_GongStructName_InstancesNb["NotePartShape"] = len(stage.NotePartShapes)
	stage.Map_GongStructName_InstancesNb["NotePortShape"] = len(stage.NotePortShapes)
	stage.Map_GongStructName_InstancesNb["NoteShape"] = len(stage.NoteShapes)
	stage.Map_GongStructName_InstancesNb["Part"] = len(stage.Parts)
	stage.Map_GongStructName_InstancesNb["PartAnchoredPath"] = len(stage.PartAnchoredPaths)
	stage.Map_GongStructName_InstancesNb["PartShape"] = len(stage.PartShapes)
	stage.Map_GongStructName_InstancesNb["Port"] = len(stage.Ports)
	stage.Map_GongStructName_InstancesNb["PortShape"] = len(stage.PortShapes)
	stage.Map_GongStructName_InstancesNb["Protocol"] = len(stage.Protocols)
	stage.Map_GongStructName_InstancesNb["ProtocolLayer"] = len(stage.ProtocolLayers)
	stage.Map_GongStructName_InstancesNb["ProtocolLayerShape"] = len(stage.ProtocolLayerShapes)
	stage.Map_GongStructName_InstancesNb["ProtocolShape"] = len(stage.ProtocolShapes)
	stage.Map_GongStructName_InstancesNb["Resource"] = len(stage.Resources)
	stage.Map_GongStructName_InstancesNb["SemanticTag"] = len(stage.SemanticTags)
	stage.Map_GongStructName_InstancesNb["System"] = len(stage.Systems)
	stage.Map_GongStructName_InstancesNb["SystemShape"] = len(stage.SystemShapes)
}

func (stage *Stage) Checkout() {
	stage.GongCheckoutOnce(make(map[any]bool))
}

func (stage *Stage) GongCheckoutOnce(visited map[any]bool) {
	if visited[stage] {
		return
	}
	visited[stage] = true
	if stage.BackRepo != nil {
		stage.BackRepo.Checkout(stage)
	}

	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
}

// backup generates backup files in the dirPath
func (stage *Stage) Backup(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.Backup(stage, dirPath)
	}
}

// Restore resets Stage & BackRepo and restores their content from the restore files in dirPath
func (stage *Stage) Restore(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.Restore(stage, dirPath)
	}
}

// backup generates backup files in the dirPath
func (stage *Stage) BackupXL(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.BackupXL(stage, dirPath)
	}
}

// Restore resets Stage & BackRepo and restores their content from the restore files in dirPath
func (stage *Stage) RestoreXL(dirPath string) {
	if stage.BackRepo != nil {
		stage.BackRepo.RestoreXL(stage, dirPath)
	}
}

// insertion point for cumulative sub template with model space calls
// Stage puts allocatedresourceshape to the model stage
func (allocatedresourceshape *AllocatedResourceShape) Stage(stage *Stage) *AllocatedResourceShape {
	__gong__stage(stage.AllocatedResourceShapes, stage.AllocatedResourceShape_stagedOrder, stage.AllocatedResourceShape_orderStaged, &stage.AllocatedResourceShapeOrder, stage.AllocatedResourceShapes_mapString, allocatedresourceshape, allocatedresourceshape.Name)
	return allocatedresourceshape
}

// StagePreserveOrder puts allocatedresourceshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AllocatedResourceShapeOrder
// - update stage.AllocatedResourceShapeOrder accordingly
func (allocatedresourceshape *AllocatedResourceShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AllocatedResourceShapes, stage.AllocatedResourceShape_stagedOrder, stage.AllocatedResourceShape_orderStaged, &stage.AllocatedResourceShapeOrder, stage.AllocatedResourceShapes_mapString, allocatedresourceshape, order, allocatedresourceshape.Name)
}

// Unstage removes allocatedresourceshape off the model stage
func (allocatedresourceshape *AllocatedResourceShape) Unstage(stage *Stage) *AllocatedResourceShape {
	__gong__unstage(stage.AllocatedResourceShapes, stage.AllocatedResourceShapes_mapString, allocatedresourceshape, allocatedresourceshape.Name)
	return allocatedresourceshape
}

// UnstageVoid removes allocatedresourceshape off the model stage
func (allocatedresourceshape *AllocatedResourceShape) UnstageVoid(stage *Stage) {
	allocatedresourceshape.Unstage(stage)
}

func (allocatedresourceshape *AllocatedResourceShape) StageVoid(stage *Stage) {
	allocatedresourceshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (allocatedresourceshape *AllocatedResourceShape) GetName() (res string) {
	if allocatedresourceshape == nil {
		return ""
	}
	return allocatedresourceshape.Name
}

// for satisfaction of GongStruct interface
func (allocatedresourceshape *AllocatedResourceShape) SetName(name string) {
	allocatedresourceshape.Name = name
}

// Stage puts allocatedsystemshape to the model stage
func (allocatedsystemshape *AllocatedSystemShape) Stage(stage *Stage) *AllocatedSystemShape {
	__gong__stage(stage.AllocatedSystemShapes, stage.AllocatedSystemShape_stagedOrder, stage.AllocatedSystemShape_orderStaged, &stage.AllocatedSystemShapeOrder, stage.AllocatedSystemShapes_mapString, allocatedsystemshape, allocatedsystemshape.Name)
	return allocatedsystemshape
}

// StagePreserveOrder puts allocatedsystemshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.AllocatedSystemShapeOrder
// - update stage.AllocatedSystemShapeOrder accordingly
func (allocatedsystemshape *AllocatedSystemShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.AllocatedSystemShapes, stage.AllocatedSystemShape_stagedOrder, stage.AllocatedSystemShape_orderStaged, &stage.AllocatedSystemShapeOrder, stage.AllocatedSystemShapes_mapString, allocatedsystemshape, order, allocatedsystemshape.Name)
}

// Unstage removes allocatedsystemshape off the model stage
func (allocatedsystemshape *AllocatedSystemShape) Unstage(stage *Stage) *AllocatedSystemShape {
	__gong__unstage(stage.AllocatedSystemShapes, stage.AllocatedSystemShapes_mapString, allocatedsystemshape, allocatedsystemshape.Name)
	return allocatedsystemshape
}

// UnstageVoid removes allocatedsystemshape off the model stage
func (allocatedsystemshape *AllocatedSystemShape) UnstageVoid(stage *Stage) {
	allocatedsystemshape.Unstage(stage)
}

func (allocatedsystemshape *AllocatedSystemShape) StageVoid(stage *Stage) {
	allocatedsystemshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (allocatedsystemshape *AllocatedSystemShape) GetName() (res string) {
	if allocatedsystemshape == nil {
		return ""
	}
	return allocatedsystemshape.Name
}

// for satisfaction of GongStruct interface
func (allocatedsystemshape *AllocatedSystemShape) SetName(name string) {
	allocatedsystemshape.Name = name
}

// Stage puts controlflow to the model stage
func (controlflow *ControlFlow) Stage(stage *Stage) *ControlFlow {
	__gong__stage(stage.ControlFlows, stage.ControlFlow_stagedOrder, stage.ControlFlow_orderStaged, &stage.ControlFlowOrder, stage.ControlFlows_mapString, controlflow, controlflow.Name)
	return controlflow
}

// StagePreserveOrder puts controlflow to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ControlFlowOrder
// - update stage.ControlFlowOrder accordingly
func (controlflow *ControlFlow) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ControlFlows, stage.ControlFlow_stagedOrder, stage.ControlFlow_orderStaged, &stage.ControlFlowOrder, stage.ControlFlows_mapString, controlflow, order, controlflow.Name)
}

// Unstage removes controlflow off the model stage
func (controlflow *ControlFlow) Unstage(stage *Stage) *ControlFlow {
	__gong__unstage(stage.ControlFlows, stage.ControlFlows_mapString, controlflow, controlflow.Name)
	return controlflow
}

// UnstageVoid removes controlflow off the model stage
func (controlflow *ControlFlow) UnstageVoid(stage *Stage) {
	controlflow.Unstage(stage)
}

func (controlflow *ControlFlow) StageVoid(stage *Stage) {
	controlflow.Stage(stage)
}

// for satisfaction of GongStruct interface
func (controlflow *ControlFlow) GetName() (res string) {
	if controlflow == nil {
		return ""
	}
	return controlflow.Name
}

// for satisfaction of GongStruct interface
func (controlflow *ControlFlow) SetName(name string) {
	controlflow.Name = name
}

// Stage puts controlflowshape to the model stage
func (controlflowshape *ControlFlowShape) Stage(stage *Stage) *ControlFlowShape {
	__gong__stage(stage.ControlFlowShapes, stage.ControlFlowShape_stagedOrder, stage.ControlFlowShape_orderStaged, &stage.ControlFlowShapeOrder, stage.ControlFlowShapes_mapString, controlflowshape, controlflowshape.Name)
	return controlflowshape
}

// StagePreserveOrder puts controlflowshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ControlFlowShapeOrder
// - update stage.ControlFlowShapeOrder accordingly
func (controlflowshape *ControlFlowShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ControlFlowShapes, stage.ControlFlowShape_stagedOrder, stage.ControlFlowShape_orderStaged, &stage.ControlFlowShapeOrder, stage.ControlFlowShapes_mapString, controlflowshape, order, controlflowshape.Name)
}

// Unstage removes controlflowshape off the model stage
func (controlflowshape *ControlFlowShape) Unstage(stage *Stage) *ControlFlowShape {
	__gong__unstage(stage.ControlFlowShapes, stage.ControlFlowShapes_mapString, controlflowshape, controlflowshape.Name)
	return controlflowshape
}

// UnstageVoid removes controlflowshape off the model stage
func (controlflowshape *ControlFlowShape) UnstageVoid(stage *Stage) {
	controlflowshape.Unstage(stage)
}

func (controlflowshape *ControlFlowShape) StageVoid(stage *Stage) {
	controlflowshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (controlflowshape *ControlFlowShape) GetName() (res string) {
	if controlflowshape == nil {
		return ""
	}
	return controlflowshape.Name
}

// for satisfaction of GongStruct interface
func (controlflowshape *ControlFlowShape) SetName(name string) {
	controlflowshape.Name = name
}

// Stage puts controlpointshape to the model stage
func (controlpointshape *ControlPointShape) Stage(stage *Stage) *ControlPointShape {
	__gong__stage(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, stage.ControlPointShapes_mapString, controlpointshape, controlpointshape.Name)
	return controlpointshape
}

// StagePreserveOrder puts controlpointshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ControlPointShapeOrder
// - update stage.ControlPointShapeOrder accordingly
func (controlpointshape *ControlPointShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder, stage.ControlPointShape_orderStaged, &stage.ControlPointShapeOrder, stage.ControlPointShapes_mapString, controlpointshape, order, controlpointshape.Name)
}

// Unstage removes controlpointshape off the model stage
func (controlpointshape *ControlPointShape) Unstage(stage *Stage) *ControlPointShape {
	__gong__unstage(stage.ControlPointShapes, stage.ControlPointShapes_mapString, controlpointshape, controlpointshape.Name)
	return controlpointshape
}

// UnstageVoid removes controlpointshape off the model stage
func (controlpointshape *ControlPointShape) UnstageVoid(stage *Stage) {
	controlpointshape.Unstage(stage)
}

func (controlpointshape *ControlPointShape) StageVoid(stage *Stage) {
	controlpointshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (controlpointshape *ControlPointShape) GetName() (res string) {
	if controlpointshape == nil {
		return ""
	}
	return controlpointshape.Name
}

// for satisfaction of GongStruct interface
func (controlpointshape *ControlPointShape) SetName(name string) {
	controlpointshape.Name = name
}

// Stage puts data to the model stage
func (data *Data) Stage(stage *Stage) *Data {
	__gong__stage(stage.Datas, stage.Data_stagedOrder, stage.Data_orderStaged, &stage.DataOrder, stage.Datas_mapString, data, data.Name)
	return data
}

// StagePreserveOrder puts data to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DataOrder
// - update stage.DataOrder accordingly
func (data *Data) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Datas, stage.Data_stagedOrder, stage.Data_orderStaged, &stage.DataOrder, stage.Datas_mapString, data, order, data.Name)
}

// Unstage removes data off the model stage
func (data *Data) Unstage(stage *Stage) *Data {
	__gong__unstage(stage.Datas, stage.Datas_mapString, data, data.Name)
	return data
}

// UnstageVoid removes data off the model stage
func (data *Data) UnstageVoid(stage *Stage) {
	data.Unstage(stage)
}

func (data *Data) StageVoid(stage *Stage) {
	data.Stage(stage)
}

// for satisfaction of GongStruct interface
func (data *Data) GetName() (res string) {
	if data == nil {
		return ""
	}
	return data.Name
}

// for satisfaction of GongStruct interface
func (data *Data) SetName(name string) {
	data.Name = name
}

// Stage puts dataflow to the model stage
func (dataflow *DataFlow) Stage(stage *Stage) *DataFlow {
	__gong__stage(stage.DataFlows, stage.DataFlow_stagedOrder, stage.DataFlow_orderStaged, &stage.DataFlowOrder, stage.DataFlows_mapString, dataflow, dataflow.Name)
	return dataflow
}

// StagePreserveOrder puts dataflow to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DataFlowOrder
// - update stage.DataFlowOrder accordingly
func (dataflow *DataFlow) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DataFlows, stage.DataFlow_stagedOrder, stage.DataFlow_orderStaged, &stage.DataFlowOrder, stage.DataFlows_mapString, dataflow, order, dataflow.Name)
}

// Unstage removes dataflow off the model stage
func (dataflow *DataFlow) Unstage(stage *Stage) *DataFlow {
	__gong__unstage(stage.DataFlows, stage.DataFlows_mapString, dataflow, dataflow.Name)
	return dataflow
}

// UnstageVoid removes dataflow off the model stage
func (dataflow *DataFlow) UnstageVoid(stage *Stage) {
	dataflow.Unstage(stage)
}

func (dataflow *DataFlow) StageVoid(stage *Stage) {
	dataflow.Stage(stage)
}

// for satisfaction of GongStruct interface
func (dataflow *DataFlow) GetName() (res string) {
	if dataflow == nil {
		return ""
	}
	return dataflow.Name
}

// for satisfaction of GongStruct interface
func (dataflow *DataFlow) SetName(name string) {
	dataflow.Name = name
}

// Stage puts dataflowshape to the model stage
func (dataflowshape *DataFlowShape) Stage(stage *Stage) *DataFlowShape {
	__gong__stage(stage.DataFlowShapes, stage.DataFlowShape_stagedOrder, stage.DataFlowShape_orderStaged, &stage.DataFlowShapeOrder, stage.DataFlowShapes_mapString, dataflowshape, dataflowshape.Name)
	return dataflowshape
}

// StagePreserveOrder puts dataflowshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DataFlowShapeOrder
// - update stage.DataFlowShapeOrder accordingly
func (dataflowshape *DataFlowShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DataFlowShapes, stage.DataFlowShape_stagedOrder, stage.DataFlowShape_orderStaged, &stage.DataFlowShapeOrder, stage.DataFlowShapes_mapString, dataflowshape, order, dataflowshape.Name)
}

// Unstage removes dataflowshape off the model stage
func (dataflowshape *DataFlowShape) Unstage(stage *Stage) *DataFlowShape {
	__gong__unstage(stage.DataFlowShapes, stage.DataFlowShapes_mapString, dataflowshape, dataflowshape.Name)
	return dataflowshape
}

// UnstageVoid removes dataflowshape off the model stage
func (dataflowshape *DataFlowShape) UnstageVoid(stage *Stage) {
	dataflowshape.Unstage(stage)
}

func (dataflowshape *DataFlowShape) StageVoid(stage *Stage) {
	dataflowshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (dataflowshape *DataFlowShape) GetName() (res string) {
	if dataflowshape == nil {
		return ""
	}
	return dataflowshape.Name
}

// for satisfaction of GongStruct interface
func (dataflowshape *DataFlowShape) SetName(name string) {
	dataflowshape.Name = name
}

// Stage puts datashape to the model stage
func (datashape *DataShape) Stage(stage *Stage) *DataShape {
	__gong__stage(stage.DataShapes, stage.DataShape_stagedOrder, stage.DataShape_orderStaged, &stage.DataShapeOrder, stage.DataShapes_mapString, datashape, datashape.Name)
	return datashape
}

// StagePreserveOrder puts datashape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DataShapeOrder
// - update stage.DataShapeOrder accordingly
func (datashape *DataShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DataShapes, stage.DataShape_stagedOrder, stage.DataShape_orderStaged, &stage.DataShapeOrder, stage.DataShapes_mapString, datashape, order, datashape.Name)
}

// Unstage removes datashape off the model stage
func (datashape *DataShape) Unstage(stage *Stage) *DataShape {
	__gong__unstage(stage.DataShapes, stage.DataShapes_mapString, datashape, datashape.Name)
	return datashape
}

// UnstageVoid removes datashape off the model stage
func (datashape *DataShape) UnstageVoid(stage *Stage) {
	datashape.Unstage(stage)
}

func (datashape *DataShape) StageVoid(stage *Stage) {
	datashape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (datashape *DataShape) GetName() (res string) {
	if datashape == nil {
		return ""
	}
	return datashape.Name
}

// for satisfaction of GongStruct interface
func (datashape *DataShape) SetName(name string) {
	datashape.Name = name
}

// Stage puts diagramlayerstate to the model stage
func (diagramlayerstate *DiagramLayerState) Stage(stage *Stage) *DiagramLayerState {
	__gong__stage(stage.DiagramLayerStates, stage.DiagramLayerState_stagedOrder, stage.DiagramLayerState_orderStaged, &stage.DiagramLayerStateOrder, stage.DiagramLayerStates_mapString, diagramlayerstate, diagramlayerstate.Name)
	return diagramlayerstate
}

// StagePreserveOrder puts diagramlayerstate to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramLayerStateOrder
// - update stage.DiagramLayerStateOrder accordingly
func (diagramlayerstate *DiagramLayerState) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramLayerStates, stage.DiagramLayerState_stagedOrder, stage.DiagramLayerState_orderStaged, &stage.DiagramLayerStateOrder, stage.DiagramLayerStates_mapString, diagramlayerstate, order, diagramlayerstate.Name)
}

// Unstage removes diagramlayerstate off the model stage
func (diagramlayerstate *DiagramLayerState) Unstage(stage *Stage) *DiagramLayerState {
	__gong__unstage(stage.DiagramLayerStates, stage.DiagramLayerStates_mapString, diagramlayerstate, diagramlayerstate.Name)
	return diagramlayerstate
}

// UnstageVoid removes diagramlayerstate off the model stage
func (diagramlayerstate *DiagramLayerState) UnstageVoid(stage *Stage) {
	diagramlayerstate.Unstage(stage)
}

func (diagramlayerstate *DiagramLayerState) StageVoid(stage *Stage) {
	diagramlayerstate.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramlayerstate *DiagramLayerState) GetName() (res string) {
	if diagramlayerstate == nil {
		return ""
	}
	return diagramlayerstate.Name
}

// for satisfaction of GongStruct interface
func (diagramlayerstate *DiagramLayerState) SetName(name string) {
	diagramlayerstate.Name = name
}

// Stage puts diagramstructure to the model stage
func (diagramstructure *DiagramStructure) Stage(stage *Stage) *DiagramStructure {
	__gong__stage(stage.DiagramStructures, stage.DiagramStructure_stagedOrder, stage.DiagramStructure_orderStaged, &stage.DiagramStructureOrder, stage.DiagramStructures_mapString, diagramstructure, diagramstructure.Name)
	return diagramstructure
}

// StagePreserveOrder puts diagramstructure to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.DiagramStructureOrder
// - update stage.DiagramStructureOrder accordingly
func (diagramstructure *DiagramStructure) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.DiagramStructures, stage.DiagramStructure_stagedOrder, stage.DiagramStructure_orderStaged, &stage.DiagramStructureOrder, stage.DiagramStructures_mapString, diagramstructure, order, diagramstructure.Name)
}

// Unstage removes diagramstructure off the model stage
func (diagramstructure *DiagramStructure) Unstage(stage *Stage) *DiagramStructure {
	__gong__unstage(stage.DiagramStructures, stage.DiagramStructures_mapString, diagramstructure, diagramstructure.Name)
	return diagramstructure
}

// UnstageVoid removes diagramstructure off the model stage
func (diagramstructure *DiagramStructure) UnstageVoid(stage *Stage) {
	diagramstructure.Unstage(stage)
}

func (diagramstructure *DiagramStructure) StageVoid(stage *Stage) {
	diagramstructure.Stage(stage)
}

// for satisfaction of GongStruct interface
func (diagramstructure *DiagramStructure) GetName() (res string) {
	if diagramstructure == nil {
		return ""
	}
	return diagramstructure.Name
}

// for satisfaction of GongStruct interface
func (diagramstructure *DiagramStructure) SetName(name string) {
	diagramstructure.Name = name
}

// Stage puts externalpartshape to the model stage
func (externalpartshape *ExternalPartShape) Stage(stage *Stage) *ExternalPartShape {
	__gong__stage(stage.ExternalPartShapes, stage.ExternalPartShape_stagedOrder, stage.ExternalPartShape_orderStaged, &stage.ExternalPartShapeOrder, stage.ExternalPartShapes_mapString, externalpartshape, externalpartshape.Name)
	return externalpartshape
}

// StagePreserveOrder puts externalpartshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ExternalPartShapeOrder
// - update stage.ExternalPartShapeOrder accordingly
func (externalpartshape *ExternalPartShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ExternalPartShapes, stage.ExternalPartShape_stagedOrder, stage.ExternalPartShape_orderStaged, &stage.ExternalPartShapeOrder, stage.ExternalPartShapes_mapString, externalpartshape, order, externalpartshape.Name)
}

// Unstage removes externalpartshape off the model stage
func (externalpartshape *ExternalPartShape) Unstage(stage *Stage) *ExternalPartShape {
	__gong__unstage(stage.ExternalPartShapes, stage.ExternalPartShapes_mapString, externalpartshape, externalpartshape.Name)
	return externalpartshape
}

// UnstageVoid removes externalpartshape off the model stage
func (externalpartshape *ExternalPartShape) UnstageVoid(stage *Stage) {
	externalpartshape.Unstage(stage)
}

func (externalpartshape *ExternalPartShape) StageVoid(stage *Stage) {
	externalpartshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (externalpartshape *ExternalPartShape) GetName() (res string) {
	if externalpartshape == nil {
		return ""
	}
	return externalpartshape.Name
}

// for satisfaction of GongStruct interface
func (externalpartshape *ExternalPartShape) SetName(name string) {
	externalpartshape.Name = name
}

// Stage puts layerdefinition to the model stage
func (layerdefinition *LayerDefinition) Stage(stage *Stage) *LayerDefinition {
	__gong__stage(stage.LayerDefinitions, stage.LayerDefinition_stagedOrder, stage.LayerDefinition_orderStaged, &stage.LayerDefinitionOrder, stage.LayerDefinitions_mapString, layerdefinition, layerdefinition.Name)
	return layerdefinition
}

// StagePreserveOrder puts layerdefinition to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LayerDefinitionOrder
// - update stage.LayerDefinitionOrder accordingly
func (layerdefinition *LayerDefinition) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.LayerDefinitions, stage.LayerDefinition_stagedOrder, stage.LayerDefinition_orderStaged, &stage.LayerDefinitionOrder, stage.LayerDefinitions_mapString, layerdefinition, order, layerdefinition.Name)
}

// Unstage removes layerdefinition off the model stage
func (layerdefinition *LayerDefinition) Unstage(stage *Stage) *LayerDefinition {
	__gong__unstage(stage.LayerDefinitions, stage.LayerDefinitions_mapString, layerdefinition, layerdefinition.Name)
	return layerdefinition
}

// UnstageVoid removes layerdefinition off the model stage
func (layerdefinition *LayerDefinition) UnstageVoid(stage *Stage) {
	layerdefinition.Unstage(stage)
}

func (layerdefinition *LayerDefinition) StageVoid(stage *Stage) {
	layerdefinition.Stage(stage)
}

// for satisfaction of GongStruct interface
func (layerdefinition *LayerDefinition) GetName() (res string) {
	if layerdefinition == nil {
		return ""
	}
	return layerdefinition.Name
}

// for satisfaction of GongStruct interface
func (layerdefinition *LayerDefinition) SetName(name string) {
	layerdefinition.Name = name
}

// Stage puts library to the model stage
func (library *Library) Stage(stage *Stage) *Library {
	__gong__stage(stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, stage.Librarys_mapString, library, library.Name)
	return library
}

// StagePreserveOrder puts library to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.LibraryOrder
// - update stage.LibraryOrder accordingly
func (library *Library) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Librarys, stage.Library_stagedOrder, stage.Library_orderStaged, &stage.LibraryOrder, stage.Librarys_mapString, library, order, library.Name)
}

// Unstage removes library off the model stage
func (library *Library) Unstage(stage *Stage) *Library {
	__gong__unstage(stage.Librarys, stage.Librarys_mapString, library, library.Name)
	return library
}

// UnstageVoid removes library off the model stage
func (library *Library) UnstageVoid(stage *Stage) {
	library.Unstage(stage)
}

func (library *Library) StageVoid(stage *Stage) {
	library.Stage(stage)
}

// for satisfaction of GongStruct interface
func (library *Library) GetName() (res string) {
	if library == nil {
		return ""
	}
	return library.Name
}

// for satisfaction of GongStruct interface
func (library *Library) SetName(name string) {
	library.Name = name
}

// Stage puts note to the model stage
func (note *Note) Stage(stage *Stage) *Note {
	__gong__stage(stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, stage.Notes_mapString, note, note.Name)
	return note
}

// StagePreserveOrder puts note to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteOrder
// - update stage.NoteOrder accordingly
func (note *Note) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Notes, stage.Note_stagedOrder, stage.Note_orderStaged, &stage.NoteOrder, stage.Notes_mapString, note, order, note.Name)
}

// Unstage removes note off the model stage
func (note *Note) Unstage(stage *Stage) *Note {
	__gong__unstage(stage.Notes, stage.Notes_mapString, note, note.Name)
	return note
}

// UnstageVoid removes note off the model stage
func (note *Note) UnstageVoid(stage *Stage) {
	note.Unstage(stage)
}

func (note *Note) StageVoid(stage *Stage) {
	note.Stage(stage)
}

// for satisfaction of GongStruct interface
func (note *Note) GetName() (res string) {
	if note == nil {
		return ""
	}
	return note.Name
}

// for satisfaction of GongStruct interface
func (note *Note) SetName(name string) {
	note.Name = name
}

// Stage puts notedataflowshape to the model stage
func (notedataflowshape *NoteDataFlowShape) Stage(stage *Stage) *NoteDataFlowShape {
	__gong__stage(stage.NoteDataFlowShapes, stage.NoteDataFlowShape_stagedOrder, stage.NoteDataFlowShape_orderStaged, &stage.NoteDataFlowShapeOrder, stage.NoteDataFlowShapes_mapString, notedataflowshape, notedataflowshape.Name)
	return notedataflowshape
}

// StagePreserveOrder puts notedataflowshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteDataFlowShapeOrder
// - update stage.NoteDataFlowShapeOrder accordingly
func (notedataflowshape *NoteDataFlowShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteDataFlowShapes, stage.NoteDataFlowShape_stagedOrder, stage.NoteDataFlowShape_orderStaged, &stage.NoteDataFlowShapeOrder, stage.NoteDataFlowShapes_mapString, notedataflowshape, order, notedataflowshape.Name)
}

// Unstage removes notedataflowshape off the model stage
func (notedataflowshape *NoteDataFlowShape) Unstage(stage *Stage) *NoteDataFlowShape {
	__gong__unstage(stage.NoteDataFlowShapes, stage.NoteDataFlowShapes_mapString, notedataflowshape, notedataflowshape.Name)
	return notedataflowshape
}

// UnstageVoid removes notedataflowshape off the model stage
func (notedataflowshape *NoteDataFlowShape) UnstageVoid(stage *Stage) {
	notedataflowshape.Unstage(stage)
}

func (notedataflowshape *NoteDataFlowShape) StageVoid(stage *Stage) {
	notedataflowshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (notedataflowshape *NoteDataFlowShape) GetName() (res string) {
	if notedataflowshape == nil {
		return ""
	}
	return notedataflowshape.Name
}

// for satisfaction of GongStruct interface
func (notedataflowshape *NoteDataFlowShape) SetName(name string) {
	notedataflowshape.Name = name
}

// Stage puts notepartshape to the model stage
func (notepartshape *NotePartShape) Stage(stage *Stage) *NotePartShape {
	__gong__stage(stage.NotePartShapes, stage.NotePartShape_stagedOrder, stage.NotePartShape_orderStaged, &stage.NotePartShapeOrder, stage.NotePartShapes_mapString, notepartshape, notepartshape.Name)
	return notepartshape
}

// StagePreserveOrder puts notepartshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NotePartShapeOrder
// - update stage.NotePartShapeOrder accordingly
func (notepartshape *NotePartShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NotePartShapes, stage.NotePartShape_stagedOrder, stage.NotePartShape_orderStaged, &stage.NotePartShapeOrder, stage.NotePartShapes_mapString, notepartshape, order, notepartshape.Name)
}

// Unstage removes notepartshape off the model stage
func (notepartshape *NotePartShape) Unstage(stage *Stage) *NotePartShape {
	__gong__unstage(stage.NotePartShapes, stage.NotePartShapes_mapString, notepartshape, notepartshape.Name)
	return notepartshape
}

// UnstageVoid removes notepartshape off the model stage
func (notepartshape *NotePartShape) UnstageVoid(stage *Stage) {
	notepartshape.Unstage(stage)
}

func (notepartshape *NotePartShape) StageVoid(stage *Stage) {
	notepartshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (notepartshape *NotePartShape) GetName() (res string) {
	if notepartshape == nil {
		return ""
	}
	return notepartshape.Name
}

// for satisfaction of GongStruct interface
func (notepartshape *NotePartShape) SetName(name string) {
	notepartshape.Name = name
}

// Stage puts noteportshape to the model stage
func (noteportshape *NotePortShape) Stage(stage *Stage) *NotePortShape {
	__gong__stage(stage.NotePortShapes, stage.NotePortShape_stagedOrder, stage.NotePortShape_orderStaged, &stage.NotePortShapeOrder, stage.NotePortShapes_mapString, noteportshape, noteportshape.Name)
	return noteportshape
}

// StagePreserveOrder puts noteportshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NotePortShapeOrder
// - update stage.NotePortShapeOrder accordingly
func (noteportshape *NotePortShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NotePortShapes, stage.NotePortShape_stagedOrder, stage.NotePortShape_orderStaged, &stage.NotePortShapeOrder, stage.NotePortShapes_mapString, noteportshape, order, noteportshape.Name)
}

// Unstage removes noteportshape off the model stage
func (noteportshape *NotePortShape) Unstage(stage *Stage) *NotePortShape {
	__gong__unstage(stage.NotePortShapes, stage.NotePortShapes_mapString, noteportshape, noteportshape.Name)
	return noteportshape
}

// UnstageVoid removes noteportshape off the model stage
func (noteportshape *NotePortShape) UnstageVoid(stage *Stage) {
	noteportshape.Unstage(stage)
}

func (noteportshape *NotePortShape) StageVoid(stage *Stage) {
	noteportshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteportshape *NotePortShape) GetName() (res string) {
	if noteportshape == nil {
		return ""
	}
	return noteportshape.Name
}

// for satisfaction of GongStruct interface
func (noteportshape *NotePortShape) SetName(name string) {
	noteportshape.Name = name
}

// Stage puts noteshape to the model stage
func (noteshape *NoteShape) Stage(stage *Stage) *NoteShape {
	__gong__stage(stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, stage.NoteShapes_mapString, noteshape, noteshape.Name)
	return noteshape
}

// StagePreserveOrder puts noteshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.NoteShapeOrder
// - update stage.NoteShapeOrder accordingly
func (noteshape *NoteShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.NoteShapes, stage.NoteShape_stagedOrder, stage.NoteShape_orderStaged, &stage.NoteShapeOrder, stage.NoteShapes_mapString, noteshape, order, noteshape.Name)
}

// Unstage removes noteshape off the model stage
func (noteshape *NoteShape) Unstage(stage *Stage) *NoteShape {
	__gong__unstage(stage.NoteShapes, stage.NoteShapes_mapString, noteshape, noteshape.Name)
	return noteshape
}

// UnstageVoid removes noteshape off the model stage
func (noteshape *NoteShape) UnstageVoid(stage *Stage) {
	noteshape.Unstage(stage)
}

func (noteshape *NoteShape) StageVoid(stage *Stage) {
	noteshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (noteshape *NoteShape) GetName() (res string) {
	if noteshape == nil {
		return ""
	}
	return noteshape.Name
}

// for satisfaction of GongStruct interface
func (noteshape *NoteShape) SetName(name string) {
	noteshape.Name = name
}

// Stage puts part to the model stage
func (part *Part) Stage(stage *Stage) *Part {
	__gong__stage(stage.Parts, stage.Part_stagedOrder, stage.Part_orderStaged, &stage.PartOrder, stage.Parts_mapString, part, part.Name)
	return part
}

// StagePreserveOrder puts part to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PartOrder
// - update stage.PartOrder accordingly
func (part *Part) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Parts, stage.Part_stagedOrder, stage.Part_orderStaged, &stage.PartOrder, stage.Parts_mapString, part, order, part.Name)
}

// Unstage removes part off the model stage
func (part *Part) Unstage(stage *Stage) *Part {
	__gong__unstage(stage.Parts, stage.Parts_mapString, part, part.Name)
	return part
}

// UnstageVoid removes part off the model stage
func (part *Part) UnstageVoid(stage *Stage) {
	part.Unstage(stage)
}

func (part *Part) StageVoid(stage *Stage) {
	part.Stage(stage)
}

// for satisfaction of GongStruct interface
func (part *Part) GetName() (res string) {
	if part == nil {
		return ""
	}
	return part.Name
}

// for satisfaction of GongStruct interface
func (part *Part) SetName(name string) {
	part.Name = name
}

// Stage puts partanchoredpath to the model stage
func (partanchoredpath *PartAnchoredPath) Stage(stage *Stage) *PartAnchoredPath {
	__gong__stage(stage.PartAnchoredPaths, stage.PartAnchoredPath_stagedOrder, stage.PartAnchoredPath_orderStaged, &stage.PartAnchoredPathOrder, stage.PartAnchoredPaths_mapString, partanchoredpath, partanchoredpath.Name)
	return partanchoredpath
}

// StagePreserveOrder puts partanchoredpath to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PartAnchoredPathOrder
// - update stage.PartAnchoredPathOrder accordingly
func (partanchoredpath *PartAnchoredPath) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.PartAnchoredPaths, stage.PartAnchoredPath_stagedOrder, stage.PartAnchoredPath_orderStaged, &stage.PartAnchoredPathOrder, stage.PartAnchoredPaths_mapString, partanchoredpath, order, partanchoredpath.Name)
}

// Unstage removes partanchoredpath off the model stage
func (partanchoredpath *PartAnchoredPath) Unstage(stage *Stage) *PartAnchoredPath {
	__gong__unstage(stage.PartAnchoredPaths, stage.PartAnchoredPaths_mapString, partanchoredpath, partanchoredpath.Name)
	return partanchoredpath
}

// UnstageVoid removes partanchoredpath off the model stage
func (partanchoredpath *PartAnchoredPath) UnstageVoid(stage *Stage) {
	partanchoredpath.Unstage(stage)
}

func (partanchoredpath *PartAnchoredPath) StageVoid(stage *Stage) {
	partanchoredpath.Stage(stage)
}

// for satisfaction of GongStruct interface
func (partanchoredpath *PartAnchoredPath) GetName() (res string) {
	if partanchoredpath == nil {
		return ""
	}
	return partanchoredpath.Name
}

// for satisfaction of GongStruct interface
func (partanchoredpath *PartAnchoredPath) SetName(name string) {
	partanchoredpath.Name = name
}

// Stage puts partshape to the model stage
func (partshape *PartShape) Stage(stage *Stage) *PartShape {
	__gong__stage(stage.PartShapes, stage.PartShape_stagedOrder, stage.PartShape_orderStaged, &stage.PartShapeOrder, stage.PartShapes_mapString, partshape, partshape.Name)
	return partshape
}

// StagePreserveOrder puts partshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PartShapeOrder
// - update stage.PartShapeOrder accordingly
func (partshape *PartShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.PartShapes, stage.PartShape_stagedOrder, stage.PartShape_orderStaged, &stage.PartShapeOrder, stage.PartShapes_mapString, partshape, order, partshape.Name)
}

// Unstage removes partshape off the model stage
func (partshape *PartShape) Unstage(stage *Stage) *PartShape {
	__gong__unstage(stage.PartShapes, stage.PartShapes_mapString, partshape, partshape.Name)
	return partshape
}

// UnstageVoid removes partshape off the model stage
func (partshape *PartShape) UnstageVoid(stage *Stage) {
	partshape.Unstage(stage)
}

func (partshape *PartShape) StageVoid(stage *Stage) {
	partshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (partshape *PartShape) GetName() (res string) {
	if partshape == nil {
		return ""
	}
	return partshape.Name
}

// for satisfaction of GongStruct interface
func (partshape *PartShape) SetName(name string) {
	partshape.Name = name
}

// Stage puts port to the model stage
func (port *Port) Stage(stage *Stage) *Port {
	__gong__stage(stage.Ports, stage.Port_stagedOrder, stage.Port_orderStaged, &stage.PortOrder, stage.Ports_mapString, port, port.Name)
	return port
}

// StagePreserveOrder puts port to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PortOrder
// - update stage.PortOrder accordingly
func (port *Port) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Ports, stage.Port_stagedOrder, stage.Port_orderStaged, &stage.PortOrder, stage.Ports_mapString, port, order, port.Name)
}

// Unstage removes port off the model stage
func (port *Port) Unstage(stage *Stage) *Port {
	__gong__unstage(stage.Ports, stage.Ports_mapString, port, port.Name)
	return port
}

// UnstageVoid removes port off the model stage
func (port *Port) UnstageVoid(stage *Stage) {
	port.Unstage(stage)
}

func (port *Port) StageVoid(stage *Stage) {
	port.Stage(stage)
}

// for satisfaction of GongStruct interface
func (port *Port) GetName() (res string) {
	if port == nil {
		return ""
	}
	return port.Name
}

// for satisfaction of GongStruct interface
func (port *Port) SetName(name string) {
	port.Name = name
}

// Stage puts portshape to the model stage
func (portshape *PortShape) Stage(stage *Stage) *PortShape {
	__gong__stage(stage.PortShapes, stage.PortShape_stagedOrder, stage.PortShape_orderStaged, &stage.PortShapeOrder, stage.PortShapes_mapString, portshape, portshape.Name)
	return portshape
}

// StagePreserveOrder puts portshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.PortShapeOrder
// - update stage.PortShapeOrder accordingly
func (portshape *PortShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.PortShapes, stage.PortShape_stagedOrder, stage.PortShape_orderStaged, &stage.PortShapeOrder, stage.PortShapes_mapString, portshape, order, portshape.Name)
}

// Unstage removes portshape off the model stage
func (portshape *PortShape) Unstage(stage *Stage) *PortShape {
	__gong__unstage(stage.PortShapes, stage.PortShapes_mapString, portshape, portshape.Name)
	return portshape
}

// UnstageVoid removes portshape off the model stage
func (portshape *PortShape) UnstageVoid(stage *Stage) {
	portshape.Unstage(stage)
}

func (portshape *PortShape) StageVoid(stage *Stage) {
	portshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (portshape *PortShape) GetName() (res string) {
	if portshape == nil {
		return ""
	}
	return portshape.Name
}

// for satisfaction of GongStruct interface
func (portshape *PortShape) SetName(name string) {
	portshape.Name = name
}

// Stage puts protocol to the model stage
func (protocol *Protocol) Stage(stage *Stage) *Protocol {
	__gong__stage(stage.Protocols, stage.Protocol_stagedOrder, stage.Protocol_orderStaged, &stage.ProtocolOrder, stage.Protocols_mapString, protocol, protocol.Name)
	return protocol
}

// StagePreserveOrder puts protocol to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProtocolOrder
// - update stage.ProtocolOrder accordingly
func (protocol *Protocol) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Protocols, stage.Protocol_stagedOrder, stage.Protocol_orderStaged, &stage.ProtocolOrder, stage.Protocols_mapString, protocol, order, protocol.Name)
}

// Unstage removes protocol off the model stage
func (protocol *Protocol) Unstage(stage *Stage) *Protocol {
	__gong__unstage(stage.Protocols, stage.Protocols_mapString, protocol, protocol.Name)
	return protocol
}

// UnstageVoid removes protocol off the model stage
func (protocol *Protocol) UnstageVoid(stage *Stage) {
	protocol.Unstage(stage)
}

func (protocol *Protocol) StageVoid(stage *Stage) {
	protocol.Stage(stage)
}

// for satisfaction of GongStruct interface
func (protocol *Protocol) GetName() (res string) {
	if protocol == nil {
		return ""
	}
	return protocol.Name
}

// for satisfaction of GongStruct interface
func (protocol *Protocol) SetName(name string) {
	protocol.Name = name
}

// Stage puts protocollayer to the model stage
func (protocollayer *ProtocolLayer) Stage(stage *Stage) *ProtocolLayer {
	__gong__stage(stage.ProtocolLayers, stage.ProtocolLayer_stagedOrder, stage.ProtocolLayer_orderStaged, &stage.ProtocolLayerOrder, stage.ProtocolLayers_mapString, protocollayer, protocollayer.Name)
	return protocollayer
}

// StagePreserveOrder puts protocollayer to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProtocolLayerOrder
// - update stage.ProtocolLayerOrder accordingly
func (protocollayer *ProtocolLayer) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ProtocolLayers, stage.ProtocolLayer_stagedOrder, stage.ProtocolLayer_orderStaged, &stage.ProtocolLayerOrder, stage.ProtocolLayers_mapString, protocollayer, order, protocollayer.Name)
}

// Unstage removes protocollayer off the model stage
func (protocollayer *ProtocolLayer) Unstage(stage *Stage) *ProtocolLayer {
	__gong__unstage(stage.ProtocolLayers, stage.ProtocolLayers_mapString, protocollayer, protocollayer.Name)
	return protocollayer
}

// UnstageVoid removes protocollayer off the model stage
func (protocollayer *ProtocolLayer) UnstageVoid(stage *Stage) {
	protocollayer.Unstage(stage)
}

func (protocollayer *ProtocolLayer) StageVoid(stage *Stage) {
	protocollayer.Stage(stage)
}

// for satisfaction of GongStruct interface
func (protocollayer *ProtocolLayer) GetName() (res string) {
	if protocollayer == nil {
		return ""
	}
	return protocollayer.Name
}

// for satisfaction of GongStruct interface
func (protocollayer *ProtocolLayer) SetName(name string) {
	protocollayer.Name = name
}

// Stage puts protocollayershape to the model stage
func (protocollayershape *ProtocolLayerShape) Stage(stage *Stage) *ProtocolLayerShape {
	__gong__stage(stage.ProtocolLayerShapes, stage.ProtocolLayerShape_stagedOrder, stage.ProtocolLayerShape_orderStaged, &stage.ProtocolLayerShapeOrder, stage.ProtocolLayerShapes_mapString, protocollayershape, protocollayershape.Name)
	return protocollayershape
}

// StagePreserveOrder puts protocollayershape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProtocolLayerShapeOrder
// - update stage.ProtocolLayerShapeOrder accordingly
func (protocollayershape *ProtocolLayerShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ProtocolLayerShapes, stage.ProtocolLayerShape_stagedOrder, stage.ProtocolLayerShape_orderStaged, &stage.ProtocolLayerShapeOrder, stage.ProtocolLayerShapes_mapString, protocollayershape, order, protocollayershape.Name)
}

// Unstage removes protocollayershape off the model stage
func (protocollayershape *ProtocolLayerShape) Unstage(stage *Stage) *ProtocolLayerShape {
	__gong__unstage(stage.ProtocolLayerShapes, stage.ProtocolLayerShapes_mapString, protocollayershape, protocollayershape.Name)
	return protocollayershape
}

// UnstageVoid removes protocollayershape off the model stage
func (protocollayershape *ProtocolLayerShape) UnstageVoid(stage *Stage) {
	protocollayershape.Unstage(stage)
}

func (protocollayershape *ProtocolLayerShape) StageVoid(stage *Stage) {
	protocollayershape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (protocollayershape *ProtocolLayerShape) GetName() (res string) {
	if protocollayershape == nil {
		return ""
	}
	return protocollayershape.Name
}

// for satisfaction of GongStruct interface
func (protocollayershape *ProtocolLayerShape) SetName(name string) {
	protocollayershape.Name = name
}

// Stage puts protocolshape to the model stage
func (protocolshape *ProtocolShape) Stage(stage *Stage) *ProtocolShape {
	__gong__stage(stage.ProtocolShapes, stage.ProtocolShape_stagedOrder, stage.ProtocolShape_orderStaged, &stage.ProtocolShapeOrder, stage.ProtocolShapes_mapString, protocolshape, protocolshape.Name)
	return protocolshape
}

// StagePreserveOrder puts protocolshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ProtocolShapeOrder
// - update stage.ProtocolShapeOrder accordingly
func (protocolshape *ProtocolShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.ProtocolShapes, stage.ProtocolShape_stagedOrder, stage.ProtocolShape_orderStaged, &stage.ProtocolShapeOrder, stage.ProtocolShapes_mapString, protocolshape, order, protocolshape.Name)
}

// Unstage removes protocolshape off the model stage
func (protocolshape *ProtocolShape) Unstage(stage *Stage) *ProtocolShape {
	__gong__unstage(stage.ProtocolShapes, stage.ProtocolShapes_mapString, protocolshape, protocolshape.Name)
	return protocolshape
}

// UnstageVoid removes protocolshape off the model stage
func (protocolshape *ProtocolShape) UnstageVoid(stage *Stage) {
	protocolshape.Unstage(stage)
}

func (protocolshape *ProtocolShape) StageVoid(stage *Stage) {
	protocolshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (protocolshape *ProtocolShape) GetName() (res string) {
	if protocolshape == nil {
		return ""
	}
	return protocolshape.Name
}

// for satisfaction of GongStruct interface
func (protocolshape *ProtocolShape) SetName(name string) {
	protocolshape.Name = name
}

// Stage puts resource to the model stage
func (resource *Resource) Stage(stage *Stage) *Resource {
	__gong__stage(stage.Resources, stage.Resource_stagedOrder, stage.Resource_orderStaged, &stage.ResourceOrder, stage.Resources_mapString, resource, resource.Name)
	return resource
}

// StagePreserveOrder puts resource to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.ResourceOrder
// - update stage.ResourceOrder accordingly
func (resource *Resource) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Resources, stage.Resource_stagedOrder, stage.Resource_orderStaged, &stage.ResourceOrder, stage.Resources_mapString, resource, order, resource.Name)
}

// Unstage removes resource off the model stage
func (resource *Resource) Unstage(stage *Stage) *Resource {
	__gong__unstage(stage.Resources, stage.Resources_mapString, resource, resource.Name)
	return resource
}

// UnstageVoid removes resource off the model stage
func (resource *Resource) UnstageVoid(stage *Stage) {
	resource.Unstage(stage)
}

func (resource *Resource) StageVoid(stage *Stage) {
	resource.Stage(stage)
}

// for satisfaction of GongStruct interface
func (resource *Resource) GetName() (res string) {
	if resource == nil {
		return ""
	}
	return resource.Name
}

// for satisfaction of GongStruct interface
func (resource *Resource) SetName(name string) {
	resource.Name = name
}

// Stage puts semantictag to the model stage
func (semantictag *SemanticTag) Stage(stage *Stage) *SemanticTag {
	__gong__stage(stage.SemanticTags, stage.SemanticTag_stagedOrder, stage.SemanticTag_orderStaged, &stage.SemanticTagOrder, stage.SemanticTags_mapString, semantictag, semantictag.Name)
	return semantictag
}

// StagePreserveOrder puts semantictag to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SemanticTagOrder
// - update stage.SemanticTagOrder accordingly
func (semantictag *SemanticTag) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SemanticTags, stage.SemanticTag_stagedOrder, stage.SemanticTag_orderStaged, &stage.SemanticTagOrder, stage.SemanticTags_mapString, semantictag, order, semantictag.Name)
}

// Unstage removes semantictag off the model stage
func (semantictag *SemanticTag) Unstage(stage *Stage) *SemanticTag {
	__gong__unstage(stage.SemanticTags, stage.SemanticTags_mapString, semantictag, semantictag.Name)
	return semantictag
}

// UnstageVoid removes semantictag off the model stage
func (semantictag *SemanticTag) UnstageVoid(stage *Stage) {
	semantictag.Unstage(stage)
}

func (semantictag *SemanticTag) StageVoid(stage *Stage) {
	semantictag.Stage(stage)
}

// for satisfaction of GongStruct interface
func (semantictag *SemanticTag) GetName() (res string) {
	if semantictag == nil {
		return ""
	}
	return semantictag.Name
}

// for satisfaction of GongStruct interface
func (semantictag *SemanticTag) SetName(name string) {
	semantictag.Name = name
}

// Stage puts system to the model stage
func (system *System) Stage(stage *Stage) *System {
	__gong__stage(stage.Systems, stage.System_stagedOrder, stage.System_orderStaged, &stage.SystemOrder, stage.Systems_mapString, system, system.Name)
	return system
}

// StagePreserveOrder puts system to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SystemOrder
// - update stage.SystemOrder accordingly
func (system *System) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.Systems, stage.System_stagedOrder, stage.System_orderStaged, &stage.SystemOrder, stage.Systems_mapString, system, order, system.Name)
}

// Unstage removes system off the model stage
func (system *System) Unstage(stage *Stage) *System {
	__gong__unstage(stage.Systems, stage.Systems_mapString, system, system.Name)
	return system
}

// UnstageVoid removes system off the model stage
func (system *System) UnstageVoid(stage *Stage) {
	system.Unstage(stage)
}

func (system *System) StageVoid(stage *Stage) {
	system.Stage(stage)
}

// for satisfaction of GongStruct interface
func (system *System) GetName() (res string) {
	if system == nil {
		return ""
	}
	return system.Name
}

// for satisfaction of GongStruct interface
func (system *System) SetName(name string) {
	system.Name = name
}

// Stage puts systemshape to the model stage
func (systemshape *SystemShape) Stage(stage *Stage) *SystemShape {
	__gong__stage(stage.SystemShapes, stage.SystemShape_stagedOrder, stage.SystemShape_orderStaged, &stage.SystemShapeOrder, stage.SystemShapes_mapString, systemshape, systemshape.Name)
	return systemshape
}

// StagePreserveOrder puts systemshape to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.SystemShapeOrder
// - update stage.SystemShapeOrder accordingly
func (systemshape *SystemShape) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.SystemShapes, stage.SystemShape_stagedOrder, stage.SystemShape_orderStaged, &stage.SystemShapeOrder, stage.SystemShapes_mapString, systemshape, order, systemshape.Name)
}

// Unstage removes systemshape off the model stage
func (systemshape *SystemShape) Unstage(stage *Stage) *SystemShape {
	__gong__unstage(stage.SystemShapes, stage.SystemShapes_mapString, systemshape, systemshape.Name)
	return systemshape
}

// UnstageVoid removes systemshape off the model stage
func (systemshape *SystemShape) UnstageVoid(stage *Stage) {
	systemshape.Unstage(stage)
}

func (systemshape *SystemShape) StageVoid(stage *Stage) {
	systemshape.Stage(stage)
}

// for satisfaction of GongStruct interface
func (systemshape *SystemShape) GetName() (res string) {
	if systemshape == nil {
		return ""
	}
	return systemshape.Name
}

// for satisfaction of GongStruct interface
func (systemshape *SystemShape) SetName(name string) {
	systemshape.Name = name
}

func (stage *Stage) Reset() {
	stage.GongResetOnce(make(map[any]bool))
}

func (stage *Stage) GongResetOnce(visited map[any]bool) { // insertion point for array reset
	__gong__resetStageType(&stage.AllocatedResourceShapes, &stage.AllocatedResourceShapes_mapString, &stage.AllocatedResourceShape_stagedOrder, &stage.AllocatedResourceShapeOrder)

	__gong__resetStageType(&stage.AllocatedSystemShapes, &stage.AllocatedSystemShapes_mapString, &stage.AllocatedSystemShape_stagedOrder, &stage.AllocatedSystemShapeOrder)

	__gong__resetStageType(&stage.ControlFlows, &stage.ControlFlows_mapString, &stage.ControlFlow_stagedOrder, &stage.ControlFlowOrder)

	__gong__resetStageType(&stage.ControlFlowShapes, &stage.ControlFlowShapes_mapString, &stage.ControlFlowShape_stagedOrder, &stage.ControlFlowShapeOrder)

	__gong__resetStageType(&stage.ControlPointShapes, &stage.ControlPointShapes_mapString, &stage.ControlPointShape_stagedOrder, &stage.ControlPointShapeOrder)

	__gong__resetStageType(&stage.Datas, &stage.Datas_mapString, &stage.Data_stagedOrder, &stage.DataOrder)

	__gong__resetStageType(&stage.DataFlows, &stage.DataFlows_mapString, &stage.DataFlow_stagedOrder, &stage.DataFlowOrder)

	__gong__resetStageType(&stage.DataFlowShapes, &stage.DataFlowShapes_mapString, &stage.DataFlowShape_stagedOrder, &stage.DataFlowShapeOrder)

	__gong__resetStageType(&stage.DataShapes, &stage.DataShapes_mapString, &stage.DataShape_stagedOrder, &stage.DataShapeOrder)

	__gong__resetStageType(&stage.DiagramLayerStates, &stage.DiagramLayerStates_mapString, &stage.DiagramLayerState_stagedOrder, &stage.DiagramLayerStateOrder)

	__gong__resetStageType(&stage.DiagramStructures, &stage.DiagramStructures_mapString, &stage.DiagramStructure_stagedOrder, &stage.DiagramStructureOrder)

	__gong__resetStageType(&stage.ExternalPartShapes, &stage.ExternalPartShapes_mapString, &stage.ExternalPartShape_stagedOrder, &stage.ExternalPartShapeOrder)

	__gong__resetStageType(&stage.LayerDefinitions, &stage.LayerDefinitions_mapString, &stage.LayerDefinition_stagedOrder, &stage.LayerDefinitionOrder)

	__gong__resetStageType(&stage.Librarys, &stage.Librarys_mapString, &stage.Library_stagedOrder, &stage.LibraryOrder)

	__gong__resetStageType(&stage.Notes, &stage.Notes_mapString, &stage.Note_stagedOrder, &stage.NoteOrder)

	__gong__resetStageType(&stage.NoteDataFlowShapes, &stage.NoteDataFlowShapes_mapString, &stage.NoteDataFlowShape_stagedOrder, &stage.NoteDataFlowShapeOrder)

	__gong__resetStageType(&stage.NotePartShapes, &stage.NotePartShapes_mapString, &stage.NotePartShape_stagedOrder, &stage.NotePartShapeOrder)

	__gong__resetStageType(&stage.NotePortShapes, &stage.NotePortShapes_mapString, &stage.NotePortShape_stagedOrder, &stage.NotePortShapeOrder)

	__gong__resetStageType(&stage.NoteShapes, &stage.NoteShapes_mapString, &stage.NoteShape_stagedOrder, &stage.NoteShapeOrder)

	__gong__resetStageType(&stage.Parts, &stage.Parts_mapString, &stage.Part_stagedOrder, &stage.PartOrder)

	__gong__resetStageType(&stage.PartAnchoredPaths, &stage.PartAnchoredPaths_mapString, &stage.PartAnchoredPath_stagedOrder, &stage.PartAnchoredPathOrder)

	__gong__resetStageType(&stage.PartShapes, &stage.PartShapes_mapString, &stage.PartShape_stagedOrder, &stage.PartShapeOrder)

	__gong__resetStageType(&stage.Ports, &stage.Ports_mapString, &stage.Port_stagedOrder, &stage.PortOrder)

	__gong__resetStageType(&stage.PortShapes, &stage.PortShapes_mapString, &stage.PortShape_stagedOrder, &stage.PortShapeOrder)

	__gong__resetStageType(&stage.Protocols, &stage.Protocols_mapString, &stage.Protocol_stagedOrder, &stage.ProtocolOrder)

	__gong__resetStageType(&stage.ProtocolLayers, &stage.ProtocolLayers_mapString, &stage.ProtocolLayer_stagedOrder, &stage.ProtocolLayerOrder)

	__gong__resetStageType(&stage.ProtocolLayerShapes, &stage.ProtocolLayerShapes_mapString, &stage.ProtocolLayerShape_stagedOrder, &stage.ProtocolLayerShapeOrder)

	__gong__resetStageType(&stage.ProtocolShapes, &stage.ProtocolShapes_mapString, &stage.ProtocolShape_stagedOrder, &stage.ProtocolShapeOrder)

	__gong__resetStageType(&stage.Resources, &stage.Resources_mapString, &stage.Resource_stagedOrder, &stage.ResourceOrder)

	__gong__resetStageType(&stage.SemanticTags, &stage.SemanticTags_mapString, &stage.SemanticTag_stagedOrder, &stage.SemanticTagOrder)

	__gong__resetStageType(&stage.Systems, &stage.Systems_mapString, &stage.System_stagedOrder, &stage.SystemOrder)

	__gong__resetStageType(&stage.SystemShapes, &stage.SystemShapes_mapString, &stage.SystemShape_stagedOrder, &stage.SystemShapeOrder)

	if visited[stage] {
		return
	}
	visited[stage] = true
	stage.StageCore.ResetExportState()
	if stage.GetProbeIF() != nil {
		stage.GetProbeIF().ResetNotifications()
	}
	if stage.IsInDeltaMode() {
		stage.ComputeReferenceAndOrders()
	}
}

// Gongstruct is the type parameter for generated generic function that allows
// - access to staged instances
// - navigation between staged instances by going backward association links between gongstruct
// - full refactoring of Gongstruct identifiers / fields
type Gongstruct interface {
	GongGetAssociationName() any
}

type GongstructBasicField interface {
	int | float64 | bool | string | time.Time | time.Duration
}

type GongtructBasicField = GongstructBasicField

// Gongstruct is the type parameter for generated generic function that allows
// - access to staged instances
// - navigation between staged instances by going backward association links between gongstruct
// - full refactoring of Gongstruct identifiers / fields
type GongstructIF interface {
	GetName() string
	SetName(string)
	StageVoid(*Stage)
	UnstageVoid(stage *Stage)
	GongGetFieldHeaders() []GongFieldHeader
	GongGetFieldValue(fieldName string, stage *Stage) GongFieldValue
	GongGetGongstructName() string
	GongGetOrder(stage *Stage) uint
	GongGetReferenceIdentifier(stage *Stage) string
	GongGetIdentifier(stage *Stage) string
	GongCopy() GongstructIF
	GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) string
	GongGetUUID(stage *Stage) string
	GongAfterCreateFromFront(stage *Stage)
	GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF)
	GongAfterDeleteFromFront(stage *Stage, front GongstructIF)
	GongIsStaged(stage *Stage) bool
	GongStageBranch(stage *Stage)
	GongUnstageBranch(stage *Stage)

	GongGetInstancesByOrder(stage *Stage) any
	GongGetInstanceFromOrder(stage *Stage, order uint) any
	GongGetInstancesMapByName(stage *Stage) any
	GongGetInstancesSet(stage *Stage) any
	GongNewInstance() any
	GongGetReverseFields() []GongReverseField
}
type GongstructPtr interface {
	GongstructIF
	comparable
}

type PointerToGongstruct = GongstructPtr

// GongUnwrapInterface extracts a non-nil GongstructIF from an interface value
// without using reflect, guarding against typed-nil concrete pointers.
func GongUnwrapInterface(v any) (GongstructIF, bool) {
	if v == nil {
		return nil, false
	}
	switch inst := v.(type) { // insertion point for interface unwrap
	case *AllocatedResourceShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *AllocatedSystemShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ControlFlow:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ControlFlowShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ControlPointShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Data:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DataFlow:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DataFlowShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DataShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramLayerState:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *DiagramStructure:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ExternalPartShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *LayerDefinition:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Library:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Note:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteDataFlowShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NotePartShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NotePortShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *NoteShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Part:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *PartAnchoredPath:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *PartShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Port:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *PortShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Protocol:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ProtocolLayer:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ProtocolLayerShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *ProtocolShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *Resource:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SemanticTag:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *System:
		if inst == nil {
			return nil, false
		}
		return inst, true
	case *SystemShape:
		if inst == nil {
			return nil, false
		}
		return inst, true
	default:
		_ = inst
	}
	return nil, false
}

// GongEqualInterface compares two interface values by their underlying staged pointer identity,
// treating both untyped nil and typed-nil concrete pointers as equal.
func GongEqualInterface(a, b any) bool {
	ia, oka := GongUnwrapInterface(a)
	ib, okb := GongUnwrapInterface(b)
	if !oka && !okb {
		return true
	}
	if oka != okb {
		return false
	}
	return any(ia) == any(ib)
}

func GongCompareGongstructByName[T GongstructPtr](a, b T) int {
	return cmp.Compare(a.GetName(), b.GetName())
}

func GongSortGongstructSetByName[T GongstructPtr](set map[T]struct{}) (sortedSlice []T) {
	for key := range set {
		sortedSlice = append(sortedSlice, key)
	}
	slices.SortFunc(sortedSlice, GongCompareGongstructByName)

	return
}

// GetInstancesSorted is the Stage method returning sorted instances of a gongstruct.
func (stage *Stage) GetInstancesSorted[T GongstructPtr]() (sortedSlice []T) {
	set := stage.GetInstancesSet[T]()
	sortedSlice = GongSortGongstructSetByName(*set)

	return
}

// GetInstancesMapByName is the Stage method returning a map of staged instances by their name.
func (stage *Stage) GetInstancesMapByName[Type GongstructIF]() map[string]Type {
	if stage == nil {
		return nil
	}
	var t Type
	if any(t) == nil {
		return nil
	}
	return t.GongGetInstancesMapByName(stage).(map[string]Type)
}

// GetInstancesSet is the Stage method returning the set of staged instances (pointer-type constraint).
func (stage *Stage) GetInstancesSet[Type GongstructPtr]() *map[Type]struct{} {
	if stage == nil {
		return nil
	}
	var t Type
	return t.GongGetInstancesSet(stage).(*map[Type]struct{})
}

// insertion point for instance with special fields
func (AllocatedResourceShape) GongGetAssociationName() any {
	return &AllocatedResourceShape{
			Part: &Part{Name: "Part"},
			Resource: &Resource{Name: "Resource"},
	}
}

func (AllocatedSystemShape) GongGetAssociationName() any {
	return &AllocatedSystemShape{
			Part: &Part{Name: "Part"},
			System: &System{Name: "System"},
	}
}

func (ControlFlow) GongGetAssociationName() any {
	return &ControlFlow{
			Start: &Port{Name: "Start"},
			End: &Port{Name: "End"},
	}
}

func (ControlFlowShape) GongGetAssociationName() any {
	return &ControlFlowShape{
			ControlFlow: &ControlFlow{Name: "ControlFlow"},
			ParentPartShape: &PartShape{Name: "ParentPartShape"},
	}
}

func (ControlPointShape) GongGetAssociationName() any {
	return &ControlPointShape{
	}
}

func (Data) GongGetAssociationName() any {
	return &Data{
			SubDatas: []*Data{{Name: "SubDatas"}},
	}
}

func (DataFlow) GongGetAssociationName() any {
	return &DataFlow{
			StartPort: &Port{Name: "StartPort"},
			EndPort: &Port{Name: "EndPort"},
			StartExternalPart: &Part{Name: "StartExternalPart"},
			EndExternalPart: &Part{Name: "EndExternalPart"},
			Datas: []*Data{{Name: "Datas"}},
			Protocol: &Protocol{Name: "Protocol"},
	}
}

func (DataFlowShape) GongGetAssociationName() any {
	return &DataFlowShape{
			DataFlow: &DataFlow{Name: "DataFlow"},
			ParentPartShape: &PartShape{Name: "ParentPartShape"},
			StartPortShape: &PortShape{Name: "StartPortShape"},
			EndPortShape: &PortShape{Name: "EndPortShape"},
			ControlPointShapes: []*ControlPointShape{{Name: "ControlPointShapes"}},
	}
}

func (DataShape) GongGetAssociationName() any {
	return &DataShape{
			Data: &Data{Name: "Data"},
			DataFlow: &DataFlow{Name: "DataFlow"},
			DataFlowShape: &DataFlowShape{Name: "DataFlowShape"},
	}
}

func (DiagramLayerState) GongGetAssociationName() any {
	return &DiagramLayerState{
			DiagramStructure: &DiagramStructure{Name: "DiagramStructure"},
			LayerDefinition: &LayerDefinition{Name: "LayerDefinition"},
	}
}

func (DiagramStructure) GongGetAssociationName() any {
	return &DiagramStructure{
			System_Shapes: []*SystemShape{{Name: "System_Shapes"}},
			SystemsWhoseNodeIsExpanded: []*System{{Name: "SystemsWhoseNodeIsExpanded"}},
			Part_Shapes: []*PartShape{{Name: "Part_Shapes"}},
			PartWhoseNodeIsExpanded: []*Part{{Name: "PartWhoseNodeIsExpanded"}},
			ExternalPart_Shapes: []*ExternalPartShape{{Name: "ExternalPart_Shapes"}},
			ExternalPartWhoseNodeIsExpanded: []*Part{{Name: "ExternalPartWhoseNodeIsExpanded"}},
			ExternalPartsWhoseOutDataFlowsNodeIsExpanded: []*Part{{Name: "ExternalPartsWhoseOutDataFlowsNodeIsExpanded"}},
			ExternalPartsWhoseInDataFlowsNodeIsExpanded: []*Part{{Name: "ExternalPartsWhoseInDataFlowsNodeIsExpanded"}},
			PortsWhoseNodeIsExpanded: []*Port{{Name: "PortsWhoseNodeIsExpanded"}},
			Port_Shapes: []*PortShape{{Name: "Port_Shapes"}},
			ControlFlowsWhoseNodeIsExpanded: []*ControlFlow{{Name: "ControlFlowsWhoseNodeIsExpanded"}},
			ControlFlow_Shapes: []*ControlFlowShape{{Name: "ControlFlow_Shapes"}},
			DataFlowsWhoseNodeIsExpanded: []*DataFlow{{Name: "DataFlowsWhoseNodeIsExpanded"}},
			DataFlow_Shapes: []*DataFlowShape{{Name: "DataFlow_Shapes"}},
			DatasWhoseNodeIsExpanded: []*Data{{Name: "DatasWhoseNodeIsExpanded"}},
			Data_Shapes: []*DataShape{{Name: "Data_Shapes"}},
			DataFlowsWhoseDataNodeIsExpanded: []*DataFlow{{Name: "DataFlowsWhoseDataNodeIsExpanded"}},
			Protocol_Shapes: []*ProtocolShape{{Name: "Protocol_Shapes"}},
			ProtocolLayer_Shapes: []*ProtocolLayerShape{{Name: "ProtocolLayer_Shapes"}},
			DataFlowsWhoseProtocolNodeIsExpanded: []*DataFlow{{Name: "DataFlowsWhoseProtocolNodeIsExpanded"}},
			AllocatedResourcesWhoseNodeIsExpanded: []*Resource{{Name: "AllocatedResourcesWhoseNodeIsExpanded"}},
			AllocatedResourceShapes: []*AllocatedResourceShape{{Name: "AllocatedResourceShapes"}},
			AllocatedSystemesWhoseNodeIsExpanded: []*System{{Name: "AllocatedSystemesWhoseNodeIsExpanded"}},
			AllocatedSystemShapes: []*AllocatedSystemShape{{Name: "AllocatedSystemShapes"}},
			Note_Shapes: []*NoteShape{{Name: "Note_Shapes"}},
			NotesWhoseNodeIsExpanded: []*Note{{Name: "NotesWhoseNodeIsExpanded"}},
			NotePortShapes: []*NotePortShape{{Name: "NotePortShapes"}},
			NotePartShapes: []*NotePartShape{{Name: "NotePartShapes"}},
			NoteDataFlowShapes: []*NoteDataFlowShape{{Name: "NoteDataFlowShapes"}},
	}
}

func (ExternalPartShape) GongGetAssociationName() any {
	return &ExternalPartShape{
			Part: &Part{Name: "Part"},
	}
}

func (LayerDefinition) GongGetAssociationName() any {
	return &LayerDefinition{
			Query: []*SemanticTag{{Name: "Query"}},
	}
}

func (Library) GongGetAssociationName() any {
	return &Library{
			SubLibraries: []*Library{{Name: "SubLibraries"}},
			SubLibrariesWhoseNodeIsExpanded: []*Library{{Name: "SubLibrariesWhoseNodeIsExpanded"}},
			RootSystemes: []*System{{Name: "RootSystemes"}},
			SystemsWhoseNodeIsExpanded: []*System{{Name: "SystemsWhoseNodeIsExpanded"}},
			RootDataFlows: []*DataFlow{{Name: "RootDataFlows"}},
			DataFlowsWhoseNodeIsExpanded: []*DataFlow{{Name: "DataFlowsWhoseNodeIsExpanded"}},
			RootDatas: []*Data{{Name: "RootDatas"}},
			DatasWhoseNodeIsExpanded: []*Data{{Name: "DatasWhoseNodeIsExpanded"}},
			RootProtocols: []*Protocol{{Name: "RootProtocols"}},
			ProtocolsWhoseNodeIsExpanded: []*Protocol{{Name: "ProtocolsWhoseNodeIsExpanded"}},
			RootProtocolLayers: []*ProtocolLayer{{Name: "RootProtocolLayers"}},
			ProtocolLayersWhoseNodeIsExpanded: []*ProtocolLayer{{Name: "ProtocolLayersWhoseNodeIsExpanded"}},
			RootResources: []*Resource{{Name: "RootResources"}},
			ResourcesWhoseNodeIsExpanded: []*Resource{{Name: "ResourcesWhoseNodeIsExpanded"}},
			PartsWhoseNodeIsExpanded: []*Part{{Name: "PartsWhoseNodeIsExpanded"}},
			RootNotes: []*Note{{Name: "RootNotes"}},
			NotesWhoseNodeIsExpanded: []*Note{{Name: "NotesWhoseNodeIsExpanded"}},
	}
}

func (Note) GongGetAssociationName() any {
	return &Note{
			Parts: []*Part{{Name: "Parts"}},
			Ports: []*Port{{Name: "Ports"}},
			DataFlows: []*DataFlow{{Name: "DataFlows"}},
	}
}

func (NoteDataFlowShape) GongGetAssociationName() any {
	return &NoteDataFlowShape{
			Note: &Note{Name: "Note"},
			DataFlow: &DataFlow{Name: "DataFlow"},
	}
}

func (NotePartShape) GongGetAssociationName() any {
	return &NotePartShape{
			Note: &Note{Name: "Note"},
			Part: &Part{Name: "Part"},
	}
}

func (NotePortShape) GongGetAssociationName() any {
	return &NotePortShape{
			Note: &Note{Name: "Note"},
			Port: &Port{Name: "Port"},
	}
}

func (NoteShape) GongGetAssociationName() any {
	return &NoteShape{
			Note: &Note{Name: "Note"},
	}
}

func (Part) GongGetAssociationName() any {
	return &Part{
			Ports: []*Port{{Name: "Ports"}},
			Type: &System{Name: "Type"},
			ControlFlows: []*ControlFlow{{Name: "ControlFlows"}},
			PortWhoseOutControlFlowsNodeIsExpanded: []*Port{{Name: "PortWhoseOutControlFlowsNodeIsExpanded"}},
			PortWhoseInControlFlowsNodeIsExpanded: []*Port{{Name: "PortWhoseInControlFlowsNodeIsExpanded"}},
			PortWhoseOutDataFlowsNodeIsExpanded: []*Port{{Name: "PortWhoseOutDataFlowsNodeIsExpanded"}},
			PortWhoseInDataFlowsNodeIsExpanded: []*Port{{Name: "PortWhoseInDataFlowsNodeIsExpanded"}},
			PartAnchoredPath: []*PartAnchoredPath{{Name: "PartAnchoredPath"}},
	}
}

func (PartAnchoredPath) GongGetAssociationName() any {
	return &PartAnchoredPath{
	}
}

func (PartShape) GongGetAssociationName() any {
	return &PartShape{
			Part: &Part{Name: "Part"},
			ParentPartShape: &PartShape{Name: "ParentPartShape"},
			SubPartsWhoseNodeIsExpanded: []*Part{{Name: "SubPartsWhoseNodeIsExpanded"}},
			PortsWhoseNodeIsExpanded: []*Port{{Name: "PortsWhoseNodeIsExpanded"}},
			ControlFlowsWhoseNodeIsExpanded: []*ControlFlow{{Name: "ControlFlowsWhoseNodeIsExpanded"}},
			DataFlowsWhoseNodeIsExpanded: []*DataFlow{{Name: "DataFlowsWhoseNodeIsExpanded"}},
	}
}

func (Port) GongGetAssociationName() any {
	return &Port{
			Protocol: &Protocol{Name: "Protocol"},
	}
}

func (PortShape) GongGetAssociationName() any {
	return &PortShape{
			Port: &Port{Name: "Port"},
			ParentPartShape: &PartShape{Name: "ParentPartShape"},
	}
}

func (Protocol) GongGetAssociationName() any {
	return &Protocol{
			ProtocolLayers: []*ProtocolLayer{{Name: "ProtocolLayers"}},
	}
}

func (ProtocolLayer) GongGetAssociationName() any {
	return &ProtocolLayer{
	}
}

func (ProtocolLayerShape) GongGetAssociationName() any {
	return &ProtocolLayerShape{
			ProtocolLayer: &ProtocolLayer{Name: "ProtocolLayer"},
			DataFlow: &DataFlow{Name: "DataFlow"},
			DataFlowShape: &DataFlowShape{Name: "DataFlowShape"},
	}
}

func (ProtocolShape) GongGetAssociationName() any {
	return &ProtocolShape{
			Protocol: &Protocol{Name: "Protocol"},
			DataFlow: &DataFlow{Name: "DataFlow"},
			DataFlowShape: &DataFlowShape{Name: "DataFlowShape"},
	}
}

func (Resource) GongGetAssociationName() any {
	return &Resource{
	}
}

func (SemanticTag) GongGetAssociationName() any {
	return &SemanticTag{
			Parts: []*Part{{Name: "Parts"}},
	}
}

func (System) GongGetAssociationName() any {
	return &System{
			DiagramStructures: []*DiagramStructure{{Name: "DiagramStructures"}},
			DiagramStructureWhoseNodeIsExpanded: []*DiagramStructure{{Name: "DiagramStructureWhoseNodeIsExpanded"}},
			SubSystemes: []*System{{Name: "SubSystemes"}},
			Parts: []*Part{{Name: "Parts"}},
			PartWhoseNodeIsExpanded: []*Part{{Name: "PartWhoseNodeIsExpanded"}},
			DataFlows: []*DataFlow{{Name: "DataFlows"}},
			ExternalParts: []*Part{{Name: "ExternalParts"}},
			ExternalPartWhoseNodeIsExpanded: []*Part{{Name: "ExternalPartWhoseNodeIsExpanded"}},
	}
}

func (SystemShape) GongGetAssociationName() any {
	return &SystemShape{
			System: &System{Name: "System"},
	}
}


// GongGetAssociationName is a generic function that returns an instance of Type
// where each association is filled with an instance whose name is the name of the association
//
// This function can be handy for generating navigation function that are refactorable
func GongGetAssociationName[Type Gongstruct]() *Type {
	var t Type
	return t.GongGetAssociationName().(*Type)
}

// GetPointerReverseMap allows backtrack navigation of any Start.Fieldname
// associations (0..1) that is a pointer from one staged Gongstruct (type Start)
// instances to another (type End)
//
// The function provides a map with keys as instances of End and values to arrays of *Start
// the map is construed by iterating over all Start instances and populationg keys with End instances
// and values with slice of Start instances
// GetPointerReverseMap is the Stage method for backtrack navigation of pointer associations.
func (stage *Stage) GetPointerReverseMap[Start, End Gongstruct](fieldname string) map[*End][]*Start {
	var ret Start

	switch any(ret).(type) {
	// insertion point of functions that provide maps for reverse associations
	// reverse maps of direct associations of AllocatedResourceShape
	case AllocatedResourceShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Part":
			res := make(map[*Part][]*AllocatedResourceShape)
			for allocatedresourceshape := range stage.AllocatedResourceShapes {
				if allocatedresourceshape.Part != nil {
					part_ := allocatedresourceshape.Part
					var allocatedresourceshapes []*AllocatedResourceShape
					_, ok := res[part_]
					if ok {
						allocatedresourceshapes = res[part_]
					} else {
						allocatedresourceshapes = make([]*AllocatedResourceShape, 0)
					}
					allocatedresourceshapes = append(allocatedresourceshapes, allocatedresourceshape)
					res[part_] = allocatedresourceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Resource":
			res := make(map[*Resource][]*AllocatedResourceShape)
			for allocatedresourceshape := range stage.AllocatedResourceShapes {
				if allocatedresourceshape.Resource != nil {
					resource_ := allocatedresourceshape.Resource
					var allocatedresourceshapes []*AllocatedResourceShape
					_, ok := res[resource_]
					if ok {
						allocatedresourceshapes = res[resource_]
					} else {
						allocatedresourceshapes = make([]*AllocatedResourceShape, 0)
					}
					allocatedresourceshapes = append(allocatedresourceshapes, allocatedresourceshape)
					res[resource_] = allocatedresourceshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of AllocatedSystemShape
	case AllocatedSystemShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Part":
			res := make(map[*Part][]*AllocatedSystemShape)
			for allocatedsystemshape := range stage.AllocatedSystemShapes {
				if allocatedsystemshape.Part != nil {
					part_ := allocatedsystemshape.Part
					var allocatedsystemshapes []*AllocatedSystemShape
					_, ok := res[part_]
					if ok {
						allocatedsystemshapes = res[part_]
					} else {
						allocatedsystemshapes = make([]*AllocatedSystemShape, 0)
					}
					allocatedsystemshapes = append(allocatedsystemshapes, allocatedsystemshape)
					res[part_] = allocatedsystemshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "System":
			res := make(map[*System][]*AllocatedSystemShape)
			for allocatedsystemshape := range stage.AllocatedSystemShapes {
				if allocatedsystemshape.System != nil {
					system_ := allocatedsystemshape.System
					var allocatedsystemshapes []*AllocatedSystemShape
					_, ok := res[system_]
					if ok {
						allocatedsystemshapes = res[system_]
					} else {
						allocatedsystemshapes = make([]*AllocatedSystemShape, 0)
					}
					allocatedsystemshapes = append(allocatedsystemshapes, allocatedsystemshape)
					res[system_] = allocatedsystemshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ControlFlow
	case ControlFlow:
		switch fieldname {
		// insertion point for per direct association field
		case "Start":
			res := make(map[*Port][]*ControlFlow)
			for controlflow := range stage.ControlFlows {
				if controlflow.Start != nil {
					port_ := controlflow.Start
					var controlflows []*ControlFlow
					_, ok := res[port_]
					if ok {
						controlflows = res[port_]
					} else {
						controlflows = make([]*ControlFlow, 0)
					}
					controlflows = append(controlflows, controlflow)
					res[port_] = controlflows
				}
			}
			return any(res).(map[*End][]*Start)
		case "End":
			res := make(map[*Port][]*ControlFlow)
			for controlflow := range stage.ControlFlows {
				if controlflow.End != nil {
					port_ := controlflow.End
					var controlflows []*ControlFlow
					_, ok := res[port_]
					if ok {
						controlflows = res[port_]
					} else {
						controlflows = make([]*ControlFlow, 0)
					}
					controlflows = append(controlflows, controlflow)
					res[port_] = controlflows
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ControlFlowShape
	case ControlFlowShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlFlow":
			res := make(map[*ControlFlow][]*ControlFlowShape)
			for controlflowshape := range stage.ControlFlowShapes {
				if controlflowshape.ControlFlow != nil {
					controlflow_ := controlflowshape.ControlFlow
					var controlflowshapes []*ControlFlowShape
					_, ok := res[controlflow_]
					if ok {
						controlflowshapes = res[controlflow_]
					} else {
						controlflowshapes = make([]*ControlFlowShape, 0)
					}
					controlflowshapes = append(controlflowshapes, controlflowshape)
					res[controlflow_] = controlflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentPartShape":
			res := make(map[*PartShape][]*ControlFlowShape)
			for controlflowshape := range stage.ControlFlowShapes {
				if controlflowshape.ParentPartShape != nil {
					partshape_ := controlflowshape.ParentPartShape
					var controlflowshapes []*ControlFlowShape
					_, ok := res[partshape_]
					if ok {
						controlflowshapes = res[partshape_]
					} else {
						controlflowshapes = make([]*ControlFlowShape, 0)
					}
					controlflowshapes = append(controlflowshapes, controlflowshape)
					res[partshape_] = controlflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ControlPointShape
	case ControlPointShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Data
	case Data:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DataFlow
	case DataFlow:
		switch fieldname {
		// insertion point for per direct association field
		case "StartPort":
			res := make(map[*Port][]*DataFlow)
			for dataflow := range stage.DataFlows {
				if dataflow.StartPort != nil {
					port_ := dataflow.StartPort
					var dataflows []*DataFlow
					_, ok := res[port_]
					if ok {
						dataflows = res[port_]
					} else {
						dataflows = make([]*DataFlow, 0)
					}
					dataflows = append(dataflows, dataflow)
					res[port_] = dataflows
				}
			}
			return any(res).(map[*End][]*Start)
		case "EndPort":
			res := make(map[*Port][]*DataFlow)
			for dataflow := range stage.DataFlows {
				if dataflow.EndPort != nil {
					port_ := dataflow.EndPort
					var dataflows []*DataFlow
					_, ok := res[port_]
					if ok {
						dataflows = res[port_]
					} else {
						dataflows = make([]*DataFlow, 0)
					}
					dataflows = append(dataflows, dataflow)
					res[port_] = dataflows
				}
			}
			return any(res).(map[*End][]*Start)
		case "StartExternalPart":
			res := make(map[*Part][]*DataFlow)
			for dataflow := range stage.DataFlows {
				if dataflow.StartExternalPart != nil {
					part_ := dataflow.StartExternalPart
					var dataflows []*DataFlow
					_, ok := res[part_]
					if ok {
						dataflows = res[part_]
					} else {
						dataflows = make([]*DataFlow, 0)
					}
					dataflows = append(dataflows, dataflow)
					res[part_] = dataflows
				}
			}
			return any(res).(map[*End][]*Start)
		case "EndExternalPart":
			res := make(map[*Part][]*DataFlow)
			for dataflow := range stage.DataFlows {
				if dataflow.EndExternalPart != nil {
					part_ := dataflow.EndExternalPart
					var dataflows []*DataFlow
					_, ok := res[part_]
					if ok {
						dataflows = res[part_]
					} else {
						dataflows = make([]*DataFlow, 0)
					}
					dataflows = append(dataflows, dataflow)
					res[part_] = dataflows
				}
			}
			return any(res).(map[*End][]*Start)
		case "Protocol":
			res := make(map[*Protocol][]*DataFlow)
			for dataflow := range stage.DataFlows {
				if dataflow.Protocol != nil {
					protocol_ := dataflow.Protocol
					var dataflows []*DataFlow
					_, ok := res[protocol_]
					if ok {
						dataflows = res[protocol_]
					} else {
						dataflows = make([]*DataFlow, 0)
					}
					dataflows = append(dataflows, dataflow)
					res[protocol_] = dataflows
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DataFlowShape
	case DataFlowShape:
		switch fieldname {
		// insertion point for per direct association field
		case "DataFlow":
			res := make(map[*DataFlow][]*DataFlowShape)
			for dataflowshape := range stage.DataFlowShapes {
				if dataflowshape.DataFlow != nil {
					dataflow_ := dataflowshape.DataFlow
					var dataflowshapes []*DataFlowShape
					_, ok := res[dataflow_]
					if ok {
						dataflowshapes = res[dataflow_]
					} else {
						dataflowshapes = make([]*DataFlowShape, 0)
					}
					dataflowshapes = append(dataflowshapes, dataflowshape)
					res[dataflow_] = dataflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentPartShape":
			res := make(map[*PartShape][]*DataFlowShape)
			for dataflowshape := range stage.DataFlowShapes {
				if dataflowshape.ParentPartShape != nil {
					partshape_ := dataflowshape.ParentPartShape
					var dataflowshapes []*DataFlowShape
					_, ok := res[partshape_]
					if ok {
						dataflowshapes = res[partshape_]
					} else {
						dataflowshapes = make([]*DataFlowShape, 0)
					}
					dataflowshapes = append(dataflowshapes, dataflowshape)
					res[partshape_] = dataflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "StartPortShape":
			res := make(map[*PortShape][]*DataFlowShape)
			for dataflowshape := range stage.DataFlowShapes {
				if dataflowshape.StartPortShape != nil {
					portshape_ := dataflowshape.StartPortShape
					var dataflowshapes []*DataFlowShape
					_, ok := res[portshape_]
					if ok {
						dataflowshapes = res[portshape_]
					} else {
						dataflowshapes = make([]*DataFlowShape, 0)
					}
					dataflowshapes = append(dataflowshapes, dataflowshape)
					res[portshape_] = dataflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "EndPortShape":
			res := make(map[*PortShape][]*DataFlowShape)
			for dataflowshape := range stage.DataFlowShapes {
				if dataflowshape.EndPortShape != nil {
					portshape_ := dataflowshape.EndPortShape
					var dataflowshapes []*DataFlowShape
					_, ok := res[portshape_]
					if ok {
						dataflowshapes = res[portshape_]
					} else {
						dataflowshapes = make([]*DataFlowShape, 0)
					}
					dataflowshapes = append(dataflowshapes, dataflowshape)
					res[portshape_] = dataflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DataShape
	case DataShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Data":
			res := make(map[*Data][]*DataShape)
			for datashape := range stage.DataShapes {
				if datashape.Data != nil {
					data_ := datashape.Data
					var datashapes []*DataShape
					_, ok := res[data_]
					if ok {
						datashapes = res[data_]
					} else {
						datashapes = make([]*DataShape, 0)
					}
					datashapes = append(datashapes, datashape)
					res[data_] = datashapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlow":
			res := make(map[*DataFlow][]*DataShape)
			for datashape := range stage.DataShapes {
				if datashape.DataFlow != nil {
					dataflow_ := datashape.DataFlow
					var datashapes []*DataShape
					_, ok := res[dataflow_]
					if ok {
						datashapes = res[dataflow_]
					} else {
						datashapes = make([]*DataShape, 0)
					}
					datashapes = append(datashapes, datashape)
					res[dataflow_] = datashapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowShape":
			res := make(map[*DataFlowShape][]*DataShape)
			for datashape := range stage.DataShapes {
				if datashape.DataFlowShape != nil {
					dataflowshape_ := datashape.DataFlowShape
					var datashapes []*DataShape
					_, ok := res[dataflowshape_]
					if ok {
						datashapes = res[dataflowshape_]
					} else {
						datashapes = make([]*DataShape, 0)
					}
					datashapes = append(datashapes, datashape)
					res[dataflowshape_] = datashapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramLayerState
	case DiagramLayerState:
		switch fieldname {
		// insertion point for per direct association field
		case "DiagramStructure":
			res := make(map[*DiagramStructure][]*DiagramLayerState)
			for diagramlayerstate := range stage.DiagramLayerStates {
				if diagramlayerstate.DiagramStructure != nil {
					diagramstructure_ := diagramlayerstate.DiagramStructure
					var diagramlayerstates []*DiagramLayerState
					_, ok := res[diagramstructure_]
					if ok {
						diagramlayerstates = res[diagramstructure_]
					} else {
						diagramlayerstates = make([]*DiagramLayerState, 0)
					}
					diagramlayerstates = append(diagramlayerstates, diagramlayerstate)
					res[diagramstructure_] = diagramlayerstates
				}
			}
			return any(res).(map[*End][]*Start)
		case "LayerDefinition":
			res := make(map[*LayerDefinition][]*DiagramLayerState)
			for diagramlayerstate := range stage.DiagramLayerStates {
				if diagramlayerstate.LayerDefinition != nil {
					layerdefinition_ := diagramlayerstate.LayerDefinition
					var diagramlayerstates []*DiagramLayerState
					_, ok := res[layerdefinition_]
					if ok {
						diagramlayerstates = res[layerdefinition_]
					} else {
						diagramlayerstates = make([]*DiagramLayerState, 0)
					}
					diagramlayerstates = append(diagramlayerstates, diagramlayerstate)
					res[layerdefinition_] = diagramlayerstates
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DiagramStructure
	case DiagramStructure:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ExternalPartShape
	case ExternalPartShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Part":
			res := make(map[*Part][]*ExternalPartShape)
			for externalpartshape := range stage.ExternalPartShapes {
				if externalpartshape.Part != nil {
					part_ := externalpartshape.Part
					var externalpartshapes []*ExternalPartShape
					_, ok := res[part_]
					if ok {
						externalpartshapes = res[part_]
					} else {
						externalpartshapes = make([]*ExternalPartShape, 0)
					}
					externalpartshapes = append(externalpartshapes, externalpartshape)
					res[part_] = externalpartshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of LayerDefinition
	case LayerDefinition:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Note
	case Note:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteDataFlowShape
	case NoteDataFlowShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteDataFlowShape)
			for notedataflowshape := range stage.NoteDataFlowShapes {
				if notedataflowshape.Note != nil {
					note_ := notedataflowshape.Note
					var notedataflowshapes []*NoteDataFlowShape
					_, ok := res[note_]
					if ok {
						notedataflowshapes = res[note_]
					} else {
						notedataflowshapes = make([]*NoteDataFlowShape, 0)
					}
					notedataflowshapes = append(notedataflowshapes, notedataflowshape)
					res[note_] = notedataflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlow":
			res := make(map[*DataFlow][]*NoteDataFlowShape)
			for notedataflowshape := range stage.NoteDataFlowShapes {
				if notedataflowshape.DataFlow != nil {
					dataflow_ := notedataflowshape.DataFlow
					var notedataflowshapes []*NoteDataFlowShape
					_, ok := res[dataflow_]
					if ok {
						notedataflowshapes = res[dataflow_]
					} else {
						notedataflowshapes = make([]*NoteDataFlowShape, 0)
					}
					notedataflowshapes = append(notedataflowshapes, notedataflowshape)
					res[dataflow_] = notedataflowshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NotePartShape
	case NotePartShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NotePartShape)
			for notepartshape := range stage.NotePartShapes {
				if notepartshape.Note != nil {
					note_ := notepartshape.Note
					var notepartshapes []*NotePartShape
					_, ok := res[note_]
					if ok {
						notepartshapes = res[note_]
					} else {
						notepartshapes = make([]*NotePartShape, 0)
					}
					notepartshapes = append(notepartshapes, notepartshape)
					res[note_] = notepartshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Part":
			res := make(map[*Part][]*NotePartShape)
			for notepartshape := range stage.NotePartShapes {
				if notepartshape.Part != nil {
					part_ := notepartshape.Part
					var notepartshapes []*NotePartShape
					_, ok := res[part_]
					if ok {
						notepartshapes = res[part_]
					} else {
						notepartshapes = make([]*NotePartShape, 0)
					}
					notepartshapes = append(notepartshapes, notepartshape)
					res[part_] = notepartshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NotePortShape
	case NotePortShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NotePortShape)
			for noteportshape := range stage.NotePortShapes {
				if noteportshape.Note != nil {
					note_ := noteportshape.Note
					var noteportshapes []*NotePortShape
					_, ok := res[note_]
					if ok {
						noteportshapes = res[note_]
					} else {
						noteportshapes = make([]*NotePortShape, 0)
					}
					noteportshapes = append(noteportshapes, noteportshape)
					res[note_] = noteportshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "Port":
			res := make(map[*Port][]*NotePortShape)
			for noteportshape := range stage.NotePortShapes {
				if noteportshape.Port != nil {
					port_ := noteportshape.Port
					var noteportshapes []*NotePortShape
					_, ok := res[port_]
					if ok {
						noteportshapes = res[port_]
					} else {
						noteportshapes = make([]*NotePortShape, 0)
					}
					noteportshapes = append(noteportshapes, noteportshape)
					res[port_] = noteportshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteShape
	case NoteShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Note":
			res := make(map[*Note][]*NoteShape)
			for noteshape := range stage.NoteShapes {
				if noteshape.Note != nil {
					note_ := noteshape.Note
					var noteshapes []*NoteShape
					_, ok := res[note_]
					if ok {
						noteshapes = res[note_]
					} else {
						noteshapes = make([]*NoteShape, 0)
					}
					noteshapes = append(noteshapes, noteshape)
					res[note_] = noteshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Part
	case Part:
		switch fieldname {
		// insertion point for per direct association field
		case "Type":
			res := make(map[*System][]*Part)
			for part := range stage.Parts {
				if part.Type != nil {
					system_ := part.Type
					var parts []*Part
					_, ok := res[system_]
					if ok {
						parts = res[system_]
					} else {
						parts = make([]*Part, 0)
					}
					parts = append(parts, part)
					res[system_] = parts
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of PartAnchoredPath
	case PartAnchoredPath:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of PartShape
	case PartShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Part":
			res := make(map[*Part][]*PartShape)
			for partshape := range stage.PartShapes {
				if partshape.Part != nil {
					part_ := partshape.Part
					var partshapes []*PartShape
					_, ok := res[part_]
					if ok {
						partshapes = res[part_]
					} else {
						partshapes = make([]*PartShape, 0)
					}
					partshapes = append(partshapes, partshape)
					res[part_] = partshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentPartShape":
			res := make(map[*PartShape][]*PartShape)
			for partshape := range stage.PartShapes {
				if partshape.ParentPartShape != nil {
					partshape_ := partshape.ParentPartShape
					var partshapes []*PartShape
					_, ok := res[partshape_]
					if ok {
						partshapes = res[partshape_]
					} else {
						partshapes = make([]*PartShape, 0)
					}
					partshapes = append(partshapes, partshape)
					res[partshape_] = partshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Port
	case Port:
		switch fieldname {
		// insertion point for per direct association field
		case "Protocol":
			res := make(map[*Protocol][]*Port)
			for port := range stage.Ports {
				if port.Protocol != nil {
					protocol_ := port.Protocol
					var ports []*Port
					_, ok := res[protocol_]
					if ok {
						ports = res[protocol_]
					} else {
						ports = make([]*Port, 0)
					}
					ports = append(ports, port)
					res[protocol_] = ports
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of PortShape
	case PortShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Port":
			res := make(map[*Port][]*PortShape)
			for portshape := range stage.PortShapes {
				if portshape.Port != nil {
					port_ := portshape.Port
					var portshapes []*PortShape
					_, ok := res[port_]
					if ok {
						portshapes = res[port_]
					} else {
						portshapes = make([]*PortShape, 0)
					}
					portshapes = append(portshapes, portshape)
					res[port_] = portshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "ParentPartShape":
			res := make(map[*PartShape][]*PortShape)
			for portshape := range stage.PortShapes {
				if portshape.ParentPartShape != nil {
					partshape_ := portshape.ParentPartShape
					var portshapes []*PortShape
					_, ok := res[partshape_]
					if ok {
						portshapes = res[partshape_]
					} else {
						portshapes = make([]*PortShape, 0)
					}
					portshapes = append(portshapes, portshape)
					res[partshape_] = portshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Protocol
	case Protocol:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProtocolLayer
	case ProtocolLayer:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProtocolLayerShape
	case ProtocolLayerShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ProtocolLayer":
			res := make(map[*ProtocolLayer][]*ProtocolLayerShape)
			for protocollayershape := range stage.ProtocolLayerShapes {
				if protocollayershape.ProtocolLayer != nil {
					protocollayer_ := protocollayershape.ProtocolLayer
					var protocollayershapes []*ProtocolLayerShape
					_, ok := res[protocollayer_]
					if ok {
						protocollayershapes = res[protocollayer_]
					} else {
						protocollayershapes = make([]*ProtocolLayerShape, 0)
					}
					protocollayershapes = append(protocollayershapes, protocollayershape)
					res[protocollayer_] = protocollayershapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlow":
			res := make(map[*DataFlow][]*ProtocolLayerShape)
			for protocollayershape := range stage.ProtocolLayerShapes {
				if protocollayershape.DataFlow != nil {
					dataflow_ := protocollayershape.DataFlow
					var protocollayershapes []*ProtocolLayerShape
					_, ok := res[dataflow_]
					if ok {
						protocollayershapes = res[dataflow_]
					} else {
						protocollayershapes = make([]*ProtocolLayerShape, 0)
					}
					protocollayershapes = append(protocollayershapes, protocollayershape)
					res[dataflow_] = protocollayershapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowShape":
			res := make(map[*DataFlowShape][]*ProtocolLayerShape)
			for protocollayershape := range stage.ProtocolLayerShapes {
				if protocollayershape.DataFlowShape != nil {
					dataflowshape_ := protocollayershape.DataFlowShape
					var protocollayershapes []*ProtocolLayerShape
					_, ok := res[dataflowshape_]
					if ok {
						protocollayershapes = res[dataflowshape_]
					} else {
						protocollayershapes = make([]*ProtocolLayerShape, 0)
					}
					protocollayershapes = append(protocollayershapes, protocollayershape)
					res[dataflowshape_] = protocollayershapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ProtocolShape
	case ProtocolShape:
		switch fieldname {
		// insertion point for per direct association field
		case "Protocol":
			res := make(map[*Protocol][]*ProtocolShape)
			for protocolshape := range stage.ProtocolShapes {
				if protocolshape.Protocol != nil {
					protocol_ := protocolshape.Protocol
					var protocolshapes []*ProtocolShape
					_, ok := res[protocol_]
					if ok {
						protocolshapes = res[protocol_]
					} else {
						protocolshapes = make([]*ProtocolShape, 0)
					}
					protocolshapes = append(protocolshapes, protocolshape)
					res[protocol_] = protocolshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlow":
			res := make(map[*DataFlow][]*ProtocolShape)
			for protocolshape := range stage.ProtocolShapes {
				if protocolshape.DataFlow != nil {
					dataflow_ := protocolshape.DataFlow
					var protocolshapes []*ProtocolShape
					_, ok := res[dataflow_]
					if ok {
						protocolshapes = res[dataflow_]
					} else {
						protocolshapes = make([]*ProtocolShape, 0)
					}
					protocolshapes = append(protocolshapes, protocolshape)
					res[dataflow_] = protocolshapes
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowShape":
			res := make(map[*DataFlowShape][]*ProtocolShape)
			for protocolshape := range stage.ProtocolShapes {
				if protocolshape.DataFlowShape != nil {
					dataflowshape_ := protocolshape.DataFlowShape
					var protocolshapes []*ProtocolShape
					_, ok := res[dataflowshape_]
					if ok {
						protocolshapes = res[dataflowshape_]
					} else {
						protocolshapes = make([]*ProtocolShape, 0)
					}
					protocolshapes = append(protocolshapes, protocolshape)
					res[dataflowshape_] = protocolshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Resource
	case Resource:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SemanticTag
	case SemanticTag:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of System
	case System:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SystemShape
	case SystemShape:
		switch fieldname {
		// insertion point for per direct association field
		case "System":
			res := make(map[*System][]*SystemShape)
			for systemshape := range stage.SystemShapes {
				if systemshape.System != nil {
					system_ := systemshape.System
					var systemshapes []*SystemShape
					_, ok := res[system_]
					if ok {
						systemshapes = res[system_]
					} else {
						systemshapes = make([]*SystemShape, 0)
					}
					systemshapes = append(systemshapes, systemshape)
					res[system_] = systemshapes
				}
			}
			return any(res).(map[*End][]*Start)
		}
	}
	return nil
}

// GetSliceOfPointersReverseMap is the Stage method for backtrack navigation of slice-of-pointers associations.
func (stage *Stage) GetSliceOfPointersReverseMap[Start, End Gongstruct](fieldname string) map[*End][]*Start {
	var ret Start

	switch any(ret).(type) {
	// insertion point of functions that provide maps for reverse associations
	// reverse maps of direct associations of AllocatedResourceShape
	case AllocatedResourceShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of AllocatedSystemShape
	case AllocatedSystemShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ControlFlow
	case ControlFlow:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ControlFlowShape
	case ControlFlowShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ControlPointShape
	case ControlPointShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Data
	case Data:
		switch fieldname {
		// insertion point for per direct association field
		case "SubDatas":
			res := make(map[*Data][]*Data)
			for data := range stage.Datas {
				for _, data_ := range data.SubDatas {
					res[data_] = append(res[data_], data)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DataFlow
	case DataFlow:
		switch fieldname {
		// insertion point for per direct association field
		case "Datas":
			res := make(map[*Data][]*DataFlow)
			for dataflow := range stage.DataFlows {
				for _, data_ := range dataflow.Datas {
					res[data_] = append(res[data_], dataflow)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DataFlowShape
	case DataFlowShape:
		switch fieldname {
		// insertion point for per direct association field
		case "ControlPointShapes":
			res := make(map[*ControlPointShape][]*DataFlowShape)
			for dataflowshape := range stage.DataFlowShapes {
				for _, controlpointshape_ := range dataflowshape.ControlPointShapes {
					res[controlpointshape_] = append(res[controlpointshape_], dataflowshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of DataShape
	case DataShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramLayerState
	case DiagramLayerState:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of DiagramStructure
	case DiagramStructure:
		switch fieldname {
		// insertion point for per direct association field
		case "System_Shapes":
			res := make(map[*SystemShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, systemshape_ := range diagramstructure.System_Shapes {
					res[systemshape_] = append(res[systemshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SystemsWhoseNodeIsExpanded":
			res := make(map[*System][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, system_ := range diagramstructure.SystemsWhoseNodeIsExpanded {
					res[system_] = append(res[system_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Part_Shapes":
			res := make(map[*PartShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, partshape_ := range diagramstructure.Part_Shapes {
					res[partshape_] = append(res[partshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PartWhoseNodeIsExpanded":
			res := make(map[*Part][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, part_ := range diagramstructure.PartWhoseNodeIsExpanded {
					res[part_] = append(res[part_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ExternalPart_Shapes":
			res := make(map[*ExternalPartShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, externalpartshape_ := range diagramstructure.ExternalPart_Shapes {
					res[externalpartshape_] = append(res[externalpartshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ExternalPartWhoseNodeIsExpanded":
			res := make(map[*Part][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, part_ := range diagramstructure.ExternalPartWhoseNodeIsExpanded {
					res[part_] = append(res[part_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ExternalPartsWhoseOutDataFlowsNodeIsExpanded":
			res := make(map[*Part][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, part_ := range diagramstructure.ExternalPartsWhoseOutDataFlowsNodeIsExpanded {
					res[part_] = append(res[part_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ExternalPartsWhoseInDataFlowsNodeIsExpanded":
			res := make(map[*Part][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, part_ := range diagramstructure.ExternalPartsWhoseInDataFlowsNodeIsExpanded {
					res[part_] = append(res[part_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PortsWhoseNodeIsExpanded":
			res := make(map[*Port][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, port_ := range diagramstructure.PortsWhoseNodeIsExpanded {
					res[port_] = append(res[port_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Port_Shapes":
			res := make(map[*PortShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, portshape_ := range diagramstructure.Port_Shapes {
					res[portshape_] = append(res[portshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ControlFlowsWhoseNodeIsExpanded":
			res := make(map[*ControlFlow][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, controlflow_ := range diagramstructure.ControlFlowsWhoseNodeIsExpanded {
					res[controlflow_] = append(res[controlflow_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ControlFlow_Shapes":
			res := make(map[*ControlFlowShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, controlflowshape_ := range diagramstructure.ControlFlow_Shapes {
					res[controlflowshape_] = append(res[controlflowshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowsWhoseNodeIsExpanded":
			res := make(map[*DataFlow][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, dataflow_ := range diagramstructure.DataFlowsWhoseNodeIsExpanded {
					res[dataflow_] = append(res[dataflow_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlow_Shapes":
			res := make(map[*DataFlowShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, dataflowshape_ := range diagramstructure.DataFlow_Shapes {
					res[dataflowshape_] = append(res[dataflowshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DatasWhoseNodeIsExpanded":
			res := make(map[*Data][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, data_ := range diagramstructure.DatasWhoseNodeIsExpanded {
					res[data_] = append(res[data_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Data_Shapes":
			res := make(map[*DataShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, datashape_ := range diagramstructure.Data_Shapes {
					res[datashape_] = append(res[datashape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowsWhoseDataNodeIsExpanded":
			res := make(map[*DataFlow][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, dataflow_ := range diagramstructure.DataFlowsWhoseDataNodeIsExpanded {
					res[dataflow_] = append(res[dataflow_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Protocol_Shapes":
			res := make(map[*ProtocolShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, protocolshape_ := range diagramstructure.Protocol_Shapes {
					res[protocolshape_] = append(res[protocolshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ProtocolLayer_Shapes":
			res := make(map[*ProtocolLayerShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, protocollayershape_ := range diagramstructure.ProtocolLayer_Shapes {
					res[protocollayershape_] = append(res[protocollayershape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowsWhoseProtocolNodeIsExpanded":
			res := make(map[*DataFlow][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, dataflow_ := range diagramstructure.DataFlowsWhoseProtocolNodeIsExpanded {
					res[dataflow_] = append(res[dataflow_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "AllocatedResourcesWhoseNodeIsExpanded":
			res := make(map[*Resource][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, resource_ := range diagramstructure.AllocatedResourcesWhoseNodeIsExpanded {
					res[resource_] = append(res[resource_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "AllocatedResourceShapes":
			res := make(map[*AllocatedResourceShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, allocatedresourceshape_ := range diagramstructure.AllocatedResourceShapes {
					res[allocatedresourceshape_] = append(res[allocatedresourceshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "AllocatedSystemesWhoseNodeIsExpanded":
			res := make(map[*System][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, system_ := range diagramstructure.AllocatedSystemesWhoseNodeIsExpanded {
					res[system_] = append(res[system_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "AllocatedSystemShapes":
			res := make(map[*AllocatedSystemShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, allocatedsystemshape_ := range diagramstructure.AllocatedSystemShapes {
					res[allocatedsystemshape_] = append(res[allocatedsystemshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Note_Shapes":
			res := make(map[*NoteShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, noteshape_ := range diagramstructure.Note_Shapes {
					res[noteshape_] = append(res[noteshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotesWhoseNodeIsExpanded":
			res := make(map[*Note][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, note_ := range diagramstructure.NotesWhoseNodeIsExpanded {
					res[note_] = append(res[note_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotePortShapes":
			res := make(map[*NotePortShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, noteportshape_ := range diagramstructure.NotePortShapes {
					res[noteportshape_] = append(res[noteportshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotePartShapes":
			res := make(map[*NotePartShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, notepartshape_ := range diagramstructure.NotePartShapes {
					res[notepartshape_] = append(res[notepartshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NoteDataFlowShapes":
			res := make(map[*NoteDataFlowShape][]*DiagramStructure)
			for diagramstructure := range stage.DiagramStructures {
				for _, notedataflowshape_ := range diagramstructure.NoteDataFlowShapes {
					res[notedataflowshape_] = append(res[notedataflowshape_], diagramstructure)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ExternalPartShape
	case ExternalPartShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of LayerDefinition
	case LayerDefinition:
		switch fieldname {
		// insertion point for per direct association field
		case "Query":
			res := make(map[*SemanticTag][]*LayerDefinition)
			for layerdefinition := range stage.LayerDefinitions {
				for _, semantictag_ := range layerdefinition.Query {
					res[semantictag_] = append(res[semantictag_], layerdefinition)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Library
	case Library:
		switch fieldname {
		// insertion point for per direct association field
		case "SubLibraries":
			res := make(map[*Library][]*Library)
			for library := range stage.Librarys {
				for _, library_ := range library.SubLibraries {
					res[library_] = append(res[library_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubLibrariesWhoseNodeIsExpanded":
			res := make(map[*Library][]*Library)
			for library := range stage.Librarys {
				for _, library_ := range library.SubLibrariesWhoseNodeIsExpanded {
					res[library_] = append(res[library_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootSystemes":
			res := make(map[*System][]*Library)
			for library := range stage.Librarys {
				for _, system_ := range library.RootSystemes {
					res[system_] = append(res[system_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SystemsWhoseNodeIsExpanded":
			res := make(map[*System][]*Library)
			for library := range stage.Librarys {
				for _, system_ := range library.SystemsWhoseNodeIsExpanded {
					res[system_] = append(res[system_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootDataFlows":
			res := make(map[*DataFlow][]*Library)
			for library := range stage.Librarys {
				for _, dataflow_ := range library.RootDataFlows {
					res[dataflow_] = append(res[dataflow_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowsWhoseNodeIsExpanded":
			res := make(map[*DataFlow][]*Library)
			for library := range stage.Librarys {
				for _, dataflow_ := range library.DataFlowsWhoseNodeIsExpanded {
					res[dataflow_] = append(res[dataflow_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootDatas":
			res := make(map[*Data][]*Library)
			for library := range stage.Librarys {
				for _, data_ := range library.RootDatas {
					res[data_] = append(res[data_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DatasWhoseNodeIsExpanded":
			res := make(map[*Data][]*Library)
			for library := range stage.Librarys {
				for _, data_ := range library.DatasWhoseNodeIsExpanded {
					res[data_] = append(res[data_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootProtocols":
			res := make(map[*Protocol][]*Library)
			for library := range stage.Librarys {
				for _, protocol_ := range library.RootProtocols {
					res[protocol_] = append(res[protocol_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ProtocolsWhoseNodeIsExpanded":
			res := make(map[*Protocol][]*Library)
			for library := range stage.Librarys {
				for _, protocol_ := range library.ProtocolsWhoseNodeIsExpanded {
					res[protocol_] = append(res[protocol_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootProtocolLayers":
			res := make(map[*ProtocolLayer][]*Library)
			for library := range stage.Librarys {
				for _, protocollayer_ := range library.RootProtocolLayers {
					res[protocollayer_] = append(res[protocollayer_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ProtocolLayersWhoseNodeIsExpanded":
			res := make(map[*ProtocolLayer][]*Library)
			for library := range stage.Librarys {
				for _, protocollayer_ := range library.ProtocolLayersWhoseNodeIsExpanded {
					res[protocollayer_] = append(res[protocollayer_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootResources":
			res := make(map[*Resource][]*Library)
			for library := range stage.Librarys {
				for _, resource_ := range library.RootResources {
					res[resource_] = append(res[resource_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ResourcesWhoseNodeIsExpanded":
			res := make(map[*Resource][]*Library)
			for library := range stage.Librarys {
				for _, resource_ := range library.ResourcesWhoseNodeIsExpanded {
					res[resource_] = append(res[resource_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PartsWhoseNodeIsExpanded":
			res := make(map[*Part][]*Library)
			for library := range stage.Librarys {
				for _, part_ := range library.PartsWhoseNodeIsExpanded {
					res[part_] = append(res[part_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "RootNotes":
			res := make(map[*Note][]*Library)
			for library := range stage.Librarys {
				for _, note_ := range library.RootNotes {
					res[note_] = append(res[note_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		case "NotesWhoseNodeIsExpanded":
			res := make(map[*Note][]*Library)
			for library := range stage.Librarys {
				for _, note_ := range library.NotesWhoseNodeIsExpanded {
					res[note_] = append(res[note_], library)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Note
	case Note:
		switch fieldname {
		// insertion point for per direct association field
		case "Parts":
			res := make(map[*Part][]*Note)
			for note := range stage.Notes {
				for _, part_ := range note.Parts {
					res[part_] = append(res[part_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Ports":
			res := make(map[*Port][]*Note)
			for note := range stage.Notes {
				for _, port_ := range note.Ports {
					res[port_] = append(res[port_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlows":
			res := make(map[*DataFlow][]*Note)
			for note := range stage.Notes {
				for _, dataflow_ := range note.DataFlows {
					res[dataflow_] = append(res[dataflow_], note)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of NoteDataFlowShape
	case NoteDataFlowShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NotePartShape
	case NotePartShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NotePortShape
	case NotePortShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of NoteShape
	case NoteShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Part
	case Part:
		switch fieldname {
		// insertion point for per direct association field
		case "Ports":
			res := make(map[*Port][]*Part)
			for part := range stage.Parts {
				for _, port_ := range part.Ports {
					res[port_] = append(res[port_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ControlFlows":
			res := make(map[*ControlFlow][]*Part)
			for part := range stage.Parts {
				for _, controlflow_ := range part.ControlFlows {
					res[controlflow_] = append(res[controlflow_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PortWhoseOutControlFlowsNodeIsExpanded":
			res := make(map[*Port][]*Part)
			for part := range stage.Parts {
				for _, port_ := range part.PortWhoseOutControlFlowsNodeIsExpanded {
					res[port_] = append(res[port_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PortWhoseInControlFlowsNodeIsExpanded":
			res := make(map[*Port][]*Part)
			for part := range stage.Parts {
				for _, port_ := range part.PortWhoseInControlFlowsNodeIsExpanded {
					res[port_] = append(res[port_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PortWhoseOutDataFlowsNodeIsExpanded":
			res := make(map[*Port][]*Part)
			for part := range stage.Parts {
				for _, port_ := range part.PortWhoseOutDataFlowsNodeIsExpanded {
					res[port_] = append(res[port_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PortWhoseInDataFlowsNodeIsExpanded":
			res := make(map[*Port][]*Part)
			for part := range stage.Parts {
				for _, port_ := range part.PortWhoseInDataFlowsNodeIsExpanded {
					res[port_] = append(res[port_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PartAnchoredPath":
			res := make(map[*PartAnchoredPath][]*Part)
			for part := range stage.Parts {
				for _, partanchoredpath_ := range part.PartAnchoredPath {
					res[partanchoredpath_] = append(res[partanchoredpath_], part)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of PartAnchoredPath
	case PartAnchoredPath:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of PartShape
	case PartShape:
		switch fieldname {
		// insertion point for per direct association field
		case "SubPartsWhoseNodeIsExpanded":
			res := make(map[*Part][]*PartShape)
			for partshape := range stage.PartShapes {
				for _, part_ := range partshape.SubPartsWhoseNodeIsExpanded {
					res[part_] = append(res[part_], partshape)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PortsWhoseNodeIsExpanded":
			res := make(map[*Port][]*PartShape)
			for partshape := range stage.PartShapes {
				for _, port_ := range partshape.PortsWhoseNodeIsExpanded {
					res[port_] = append(res[port_], partshape)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ControlFlowsWhoseNodeIsExpanded":
			res := make(map[*ControlFlow][]*PartShape)
			for partshape := range stage.PartShapes {
				for _, controlflow_ := range partshape.ControlFlowsWhoseNodeIsExpanded {
					res[controlflow_] = append(res[controlflow_], partshape)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlowsWhoseNodeIsExpanded":
			res := make(map[*DataFlow][]*PartShape)
			for partshape := range stage.PartShapes {
				for _, dataflow_ := range partshape.DataFlowsWhoseNodeIsExpanded {
					res[dataflow_] = append(res[dataflow_], partshape)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of Port
	case Port:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of PortShape
	case PortShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Protocol
	case Protocol:
		switch fieldname {
		// insertion point for per direct association field
		case "ProtocolLayers":
			res := make(map[*ProtocolLayer][]*Protocol)
			for protocol := range stage.Protocols {
				for _, protocollayer_ := range protocol.ProtocolLayers {
					res[protocollayer_] = append(res[protocollayer_], protocol)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of ProtocolLayer
	case ProtocolLayer:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProtocolLayerShape
	case ProtocolLayerShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of ProtocolShape
	case ProtocolShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of Resource
	case Resource:
		switch fieldname {
		// insertion point for per direct association field
		}
	// reverse maps of direct associations of SemanticTag
	case SemanticTag:
		switch fieldname {
		// insertion point for per direct association field
		case "Parts":
			res := make(map[*Part][]*SemanticTag)
			for semantictag := range stage.SemanticTags {
				for _, part_ := range semantictag.Parts {
					res[part_] = append(res[part_], semantictag)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of System
	case System:
		switch fieldname {
		// insertion point for per direct association field
		case "DiagramStructures":
			res := make(map[*DiagramStructure][]*System)
			for system := range stage.Systems {
				for _, diagramstructure_ := range system.DiagramStructures {
					res[diagramstructure_] = append(res[diagramstructure_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DiagramStructureWhoseNodeIsExpanded":
			res := make(map[*DiagramStructure][]*System)
			for system := range stage.Systems {
				for _, diagramstructure_ := range system.DiagramStructureWhoseNodeIsExpanded {
					res[diagramstructure_] = append(res[diagramstructure_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "SubSystemes":
			res := make(map[*System][]*System)
			for system := range stage.Systems {
				for _, system_ := range system.SubSystemes {
					res[system_] = append(res[system_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "Parts":
			res := make(map[*Part][]*System)
			for system := range stage.Systems {
				for _, part_ := range system.Parts {
					res[part_] = append(res[part_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "PartWhoseNodeIsExpanded":
			res := make(map[*Part][]*System)
			for system := range stage.Systems {
				for _, part_ := range system.PartWhoseNodeIsExpanded {
					res[part_] = append(res[part_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "DataFlows":
			res := make(map[*DataFlow][]*System)
			for system := range stage.Systems {
				for _, dataflow_ := range system.DataFlows {
					res[dataflow_] = append(res[dataflow_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ExternalParts":
			res := make(map[*Part][]*System)
			for system := range stage.Systems {
				for _, part_ := range system.ExternalParts {
					res[part_] = append(res[part_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		case "ExternalPartWhoseNodeIsExpanded":
			res := make(map[*Part][]*System)
			for system := range stage.Systems {
				for _, part_ := range system.ExternalPartWhoseNodeIsExpanded {
					res[part_] = append(res[part_], system)
				}
			}
			return any(res).(map[*End][]*Start)
		}
	// reverse maps of direct associations of SystemShape
	case SystemShape:
		switch fieldname {
		// insertion point for per direct association field
		}
	}
	return nil
}

// GongNewInstance creates a new instance of the Gongstruct
func GongNewInstance[Type GongstructPtr]() (res Type) {
	var t Type
	return t.GongNewInstance().(Type)
}

func NewInstance[Type GongstructPtr]() (res Type) {
	return GongNewInstance[Type]()
}

func (stage *Stage) GongNewInstance[Type GongstructPtr]() (res Type) {
	res = GongNewInstance[Type]()
	var zero Type
	if res != zero {
		res.StageVoid(stage)
	}
	return res
}

func (stage *Stage) NewInstance[Type GongstructPtr]() (res Type) {
	return stage.GongNewInstance[Type]()
}

// GongGetPointerToGongstructName returns the name of the Gongstruct
// this can be usefull if one want program robust to refactoring
func GongGetPointerToGongstructName[Type GongstructIF]() (res string) {
	var t Type
	if any(t) == nil {
		return ""
	}
	return t.GongGetGongstructName()
}

func GetPointerToGongstructName[Type GongstructIF]() (res string) {
	return GongGetPointerToGongstructName[Type]()
}

type GongReverseField struct {
	GongstructName string
	Fieldname      string
}

type ReverseField = GongReverseField

// insertion point for generic get reverse fields
func (*AllocatedResourceShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "AllocatedResourceShapes",
		},
	}
}

func (*AllocatedSystemShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "AllocatedSystemShapes",
		},
	}
}

func (*ControlFlow) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ControlFlowsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Part",
			Fieldname: "ControlFlows",
		},
		{
			GongstructName: "PartShape",
			Fieldname: "ControlFlowsWhoseNodeIsExpanded",
		},
	}
}

func (*ControlFlowShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ControlFlow_Shapes",
		},
	}
}

func (*ControlPointShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DataFlowShape",
			Fieldname: "ControlPointShapes",
		},
	}
}

func (*Data) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Data",
			Fieldname: "SubDatas",
		},
		{
			GongstructName: "DataFlow",
			Fieldname: "Datas",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "DatasWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootDatas",
		},
		{
			GongstructName: "Library",
			Fieldname: "DatasWhoseNodeIsExpanded",
		},
	}
}

func (*DataFlow) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "DataFlowsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "DataFlowsWhoseDataNodeIsExpanded",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "DataFlowsWhoseProtocolNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootDataFlows",
		},
		{
			GongstructName: "Library",
			Fieldname: "DataFlowsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Note",
			Fieldname: "DataFlows",
		},
		{
			GongstructName: "PartShape",
			Fieldname: "DataFlowsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "System",
			Fieldname: "DataFlows",
		},
	}
}

func (*DataFlowShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "DataFlow_Shapes",
		},
	}
}

func (*DataShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "Data_Shapes",
		},
	}
}

func (*DiagramLayerState) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*DiagramStructure) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "System",
			Fieldname: "DiagramStructures",
		},
		{
			GongstructName: "System",
			Fieldname: "DiagramStructureWhoseNodeIsExpanded",
		},
	}
}

func (*ExternalPartShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ExternalPart_Shapes",
		},
	}
}

func (*LayerDefinition) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
	}
}

func (*Library) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "SubLibraries",
		},
		{
			GongstructName: "Library",
			Fieldname: "SubLibrariesWhoseNodeIsExpanded",
		},
	}
}

func (*Note) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "NotesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootNotes",
		},
		{
			GongstructName: "Library",
			Fieldname: "NotesWhoseNodeIsExpanded",
		},
	}
}

func (*NoteDataFlowShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "NoteDataFlowShapes",
		},
	}
}

func (*NotePartShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "NotePartShapes",
		},
	}
}

func (*NotePortShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "NotePortShapes",
		},
	}
}

func (*NoteShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "Note_Shapes",
		},
	}
}

func (*Part) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "PartWhoseNodeIsExpanded",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ExternalPartWhoseNodeIsExpanded",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ExternalPartsWhoseOutDataFlowsNodeIsExpanded",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ExternalPartsWhoseInDataFlowsNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "PartsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Note",
			Fieldname: "Parts",
		},
		{
			GongstructName: "PartShape",
			Fieldname: "SubPartsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "SemanticTag",
			Fieldname: "Parts",
		},
		{
			GongstructName: "System",
			Fieldname: "Parts",
		},
		{
			GongstructName: "System",
			Fieldname: "PartWhoseNodeIsExpanded",
		},
		{
			GongstructName: "System",
			Fieldname: "ExternalParts",
		},
		{
			GongstructName: "System",
			Fieldname: "ExternalPartWhoseNodeIsExpanded",
		},
	}
}

func (*PartAnchoredPath) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Part",
			Fieldname: "PartAnchoredPath",
		},
	}
}

func (*PartShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "Part_Shapes",
		},
	}
}

func (*Port) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "PortsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Note",
			Fieldname: "Ports",
		},
		{
			GongstructName: "Part",
			Fieldname: "Ports",
		},
		{
			GongstructName: "Part",
			Fieldname: "PortWhoseOutControlFlowsNodeIsExpanded",
		},
		{
			GongstructName: "Part",
			Fieldname: "PortWhoseInControlFlowsNodeIsExpanded",
		},
		{
			GongstructName: "Part",
			Fieldname: "PortWhoseOutDataFlowsNodeIsExpanded",
		},
		{
			GongstructName: "Part",
			Fieldname: "PortWhoseInDataFlowsNodeIsExpanded",
		},
		{
			GongstructName: "PartShape",
			Fieldname: "PortsWhoseNodeIsExpanded",
		},
	}
}

func (*PortShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "Port_Shapes",
		},
	}
}

func (*Protocol) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "RootProtocols",
		},
		{
			GongstructName: "Library",
			Fieldname: "ProtocolsWhoseNodeIsExpanded",
		},
	}
}

func (*ProtocolLayer) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "Library",
			Fieldname: "RootProtocolLayers",
		},
		{
			GongstructName: "Library",
			Fieldname: "ProtocolLayersWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Protocol",
			Fieldname: "ProtocolLayers",
		},
	}
}

func (*ProtocolLayerShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "ProtocolLayer_Shapes",
		},
	}
}

func (*ProtocolShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "Protocol_Shapes",
		},
	}
}

func (*Resource) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "AllocatedResourcesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootResources",
		},
		{
			GongstructName: "Library",
			Fieldname: "ResourcesWhoseNodeIsExpanded",
		},
	}
}

func (*SemanticTag) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "LayerDefinition",
			Fieldname: "Query",
		},
	}
}

func (*System) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "SystemsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "DiagramStructure",
			Fieldname: "AllocatedSystemesWhoseNodeIsExpanded",
		},
		{
			GongstructName: "Library",
			Fieldname: "RootSystemes",
		},
		{
			GongstructName: "Library",
			Fieldname: "SystemsWhoseNodeIsExpanded",
		},
		{
			GongstructName: "System",
			Fieldname: "SubSystemes",
		},
	}
}

func (*SystemShape) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ 
		{
			GongstructName: "DiagramStructure",
			Fieldname: "System_Shapes",
		},
	}
}


func GongGetReverseFields[Type GongstructIF]() (res []GongReverseField) {
	var t Type
	if any(t) == nil {
		return nil
	}
	return t.GongGetReverseFields()
}

func GetReverseFields[Type GongstructIF]() (res []GongReverseField) {
	return GongGetReverseFields[Type]()
}

// insertion point for get fields header method
func (allocatedresourceshape *AllocatedResourceShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Part",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "Resource",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Resource",
		},
	}
	return
}

func (allocatedsystemshape *AllocatedSystemShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Part",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "System",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "System",
		},
	}
	return
}

func (controlflow *ControlFlow) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Start",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "End",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Port",
		},
	}
	return
}

func (controlflowshape *ControlFlowShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlFlow",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ControlFlow",
		},
		{
			Name:                 "ParentPartShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PartShape",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (controlpointshape *ControlPointShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "X_Relative",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y_Relative",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsStartShapeTheClosestShape",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (data *Data) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Acronym",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "SubDatas",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Data",
		},
		{
			Name:               "IsSubDatasNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "SVG_Path",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "InverseAppliedScaling",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "IF_to_data_correspondences",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_data_correspondence",
		},
	}
	return
}

func (dataflow *DataFlow) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "StartPort",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "EndPort",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "StartExternalPart",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "EndExternalPart",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "Datas",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Data",
		},
		{
			Name:                 "Protocol",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Protocol",
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Direction",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "DataFlowDirection",
		},
		{
			Name:               "IsDatasNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsProtocolNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Type",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "DataFlowType",
		},
	}
	return
}

func (dataflowshape *DataFlowShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "DataFlow",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "ParentPartShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PartShape",
		},
		{
			Name:                 "StartPortShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PortShape",
		},
		{
			Name:                 "EndPortShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PortShape",
		},
		{
			Name:               "IsProtocolNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsOrthogonal",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ControlPointShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlPointShape",
		},
	}
	return
}

func (datashape *DataShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Data",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Data",
		},
		{
			Name:                 "DataFlow",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "DataFlowShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlowShape",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (diagramlayerstate *DiagramLayerState) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "DiagramStructure",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DiagramStructure",
		},
		{
			Name:                 "LayerDefinition",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "LayerDefinition",
		},
	}
	return
}

func (diagramstructure *DiagramStructure) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsChecked",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsEditable_",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsShowPrefix",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsShowPivotCorrespondences",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "DefaultBoxWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "DefaultBoxHeigth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsWithDiscretePorts",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "System_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SystemShape",
		},
		{
			Name:               "IsSystemsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SystemsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:                 "Part_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "PartShape",
		},
		{
			Name:               "IsPartsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "PartWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "ExternalPart_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ExternalPartShape",
		},
		{
			Name:               "IsExternalPartsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ExternalPartWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "ExternalPartsWhoseOutDataFlowsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "ExternalPartsWhoseInDataFlowsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "PortsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "Port_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "PortShape",
		},
		{
			Name:                 "ControlFlowsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlFlow",
		},
		{
			Name:                 "ControlFlow_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlFlowShape",
		},
		{
			Name:                 "DataFlowsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "DataFlow_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlowShape",
		},
		{
			Name:                 "DatasWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Data",
		},
		{
			Name:                 "Data_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataShape",
		},
		{
			Name:                 "DataFlowsWhoseDataNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "Protocol_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProtocolShape",
		},
		{
			Name:                 "ProtocolLayer_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProtocolLayerShape",
		},
		{
			Name:                 "DataFlowsWhoseProtocolNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "AllocatedResourcesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Resource",
		},
		{
			Name:                 "AllocatedResourceShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AllocatedResourceShape",
		},
		{
			Name:                 "AllocatedSystemesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:                 "AllocatedSystemShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "AllocatedSystemShape",
		},
		{
			Name:                 "Note_Shapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteShape",
		},
		{
			Name:                 "NotesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsNotesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "NotePortShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NotePortShape",
		},
		{
			Name:                 "NotePartShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NotePartShape",
		},
		{
			Name:                 "NoteDataFlowShapes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "NoteDataFlowShape",
		},
	}
	return
}

func (externalpartshape *ExternalPartShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Part",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "TailHeigth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
	}
	return
}

func (layerdefinition *LayerDefinition) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Query",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "SemanticTag",
		},
	}
	return
}

func (library *Library) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsRootLibrary",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPortAndDataFlowNamesAutoGenerated",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPortAndDataFlowProtocolConsistencyRelaxed",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SubLibraries",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Library",
		},
		{
			Name:               "IsSubLibrariesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SubLibrariesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Library",
		},
		{
			Name:               "NbPixPerCharacter",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "LogoSVGFile",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "RootSystemes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:               "IsSystemesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SystemsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:                 "RootDataFlows",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:               "IsDataFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DataFlowsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "RootDatas",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Data",
		},
		{
			Name:               "IsDatasNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DatasWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Data",
		},
		{
			Name:                 "RootProtocols",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Protocol",
		},
		{
			Name:               "IsProtocolsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ProtocolsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Protocol",
		},
		{
			Name:                 "RootProtocolLayers",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProtocolLayer",
		},
		{
			Name:               "IsProtocolLayersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ProtocolLayersWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProtocolLayer",
		},
		{
			Name:                 "RootResources",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Resource",
		},
		{
			Name:               "IsResourcesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ResourcesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Resource",
		},
		{
			Name:                 "PartsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "RootNotes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsNotesNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "NotesWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Note",
		},
		{
			Name:               "IsExpandedTmp",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (note *Note) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPartsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Parts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:               "IsPortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "Ports",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:               "IsDataFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "DataFlows",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
	}
	return
}

func (notedataflowshape *NoteDataFlowShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "DataFlow",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (notepartshape *NotePartShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Part",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (noteportshape *NotePortShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:                 "Port",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Port",
		},
		{
			Name:               "StartRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "EndRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "StartOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:                 "EndOrientation",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "OrientationType",
		},
		{
			Name:               "CornerOffsetRatio",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (noteshape *NoteShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Note",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Note",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (part *Part) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Ports",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "Type",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "System",
		},
		{
			Name:               "IsControlFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ControlFlows",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlFlow",
		},
		{
			Name:                 "PortWhoseOutControlFlowsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "PortWhoseInControlFlowsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:               "IsDataFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "PortWhoseOutDataFlowsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "PortWhoseInDataFlowsNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "PartAnchoredPath",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "PartAnchoredPath",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsTypePartsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsTypeDataFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "IF_to_allocations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_allocation",
		},
	}
	return
}

func (partanchoredpath *PartAnchoredPath) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Definition",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "X_Offset",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y_Offset",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "RectAnchorType",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "RectAnchorType",
		},
		{
			Name:               "ScalePropotionnally",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "AppliedScaling",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeDashArrayWhenSelected",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Transform",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (partshape *PartShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Part",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "ParentPartShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PartShape",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPortsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsControlFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsTypePartsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsTypeDataFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SubPartsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "PortsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Port",
		},
		{
			Name:                 "ControlFlowsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ControlFlow",
		},
		{
			Name:                 "DataFlowsWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (port *Port) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Protocol",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Protocol",
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (portshape *PortShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Port",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Port",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ParentPartShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "PartShape",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (protocol *Protocol) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Acronym",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ProtocolLayers",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "ProtocolLayer",
		},
		{
			Name:               "IsProtocolLayersNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (protocollayer *ProtocolLayer) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Acronym",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
	}
	return
}

func (protocollayershape *ProtocolLayerShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "ProtocolLayer",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "ProtocolLayer",
		},
		{
			Name:                 "DataFlow",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "DataFlowShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlowShape",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (protocolshape *ProtocolShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Protocol",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "Protocol",
		},
		{
			Name:                 "DataFlow",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:                 "DataFlowShape",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "DataFlowShape",
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

func (resource *Resource) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Acronym",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "SVG_Path",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "InverseAppliedScaling",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
	}
	return
}

func (semantictag *SemanticTag) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "Parts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
	}
	return
}

func (system *System) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "Description",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "ComputedPrefix",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "SVG_Path",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "InverseAppliedScaling",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:                 "DiagramStructures",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramStructure",
		},
		{
			Name:                 "DiagramStructureWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DiagramStructure",
		},
		{
			Name:               "IsSubSystemNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "SubSystemes",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "System",
		},
		{
			Name:                 "Parts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "PartWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "DataFlows",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "DataFlow",
		},
		{
			Name:               "IsDataFlowsNodeExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:                 "ExternalParts",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "ExternalPartWhoseNodeIsExpanded",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "Part",
		},
		{
			Name:                 "IF_to_allocations",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "IF_to_allocation",
		},
	}
	return
}

func (systemshape *SystemShape) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers
	res = []GongFieldHeader{
		{
			Name:               "Name",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:                 "System",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "System",
		},
		{
			Name:               "IsExpanded",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "X",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Y",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Width",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Height",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "IsHidden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "IsPresentationOverridden",
			GongFieldValueType: GongFieldValueTypeBool,
		},
		{
			Name:               "Color",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FillOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "Stroke",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "StrokeWidth",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeOpacity",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "StrokeDashArray",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "RX",
			GongFieldValueType: GongFieldValueTypeFloat,
		},
		{
			Name:               "FontSize",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontWeight",
			GongFieldValueType: GongFieldValueTypeString,
		},
		{
			Name:               "FontColor",
			GongFieldValueType: GongFieldValueTypeString,
		},
	}
	return
}

// GongGetFieldsFromPointer return the array of the fields
func GongGetFieldsFromPointer[Type GongstructPtr]() (res []GongFieldHeader) {
	var ret Type
	return ret.GongGetFieldHeaders()
}

func GetFieldsFromPointer[Type GongstructPtr]() (res []GongFieldHeader) {
	return GongGetFieldsFromPointer[Type]()
}

type GongFieldValueType string

const (
	GongFieldValueTypeInt             GongFieldValueType = "GongFieldValueTypeInt"
	GongFieldValueTypeIntDuration     GongFieldValueType = "GongFieldValueTypeIntDuration"
	GongFieldValueTypeFloat           GongFieldValueType = "GongFieldValueTypeFloat"
	GongFieldValueTypeBool            GongFieldValueType = "GongFieldValueTypeBool"
	GongFieldValueTypeString          GongFieldValueType = "GongFieldValueTypeString"
	GongFieldValueTypeDate            GongFieldValueType = "GongFieldValueTypeDate"
	GongFieldValueTypeBasicKind       GongFieldValueType = "GongFieldValueTypeBasicKind"
	GongFieldValueTypePointer         GongFieldValueType = "GongFieldValueTypePointer"
	GongFieldValueTypeSliceOfPointers GongFieldValueType = "GongFieldValueTypeSliceOfPointers"
)

type GongFieldValue struct {
	GongFieldValueType
	valueString string
	valueInt    int
	valueFloat  float64
	valueBool   bool

	// in case of a pointer, the ID of the pointed element
	// in case of a slice of pointers, the IDs, separated by semi columbs
	ids string
}

type GongFieldHeader struct {
	Name string
	GongFieldValueType
	TargetGongstructName string
}

func (gongValueField *GongFieldValue) GetValueString() string {
	return gongValueField.valueString
}

func (gongValueField *GongFieldValue) GetValueInt() int {
	return gongValueField.valueInt
}

func (gongValueField *GongFieldValue) GetValueFloat() float64 {
	return gongValueField.valueFloat
}

func (gongValueField *GongFieldValue) GetValueBool() bool {
	return gongValueField.valueBool
}

// insertion point for generic get gongstruct field value
func (allocatedresourceshape *AllocatedResourceShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = allocatedresourceshape.Name
	case "Part":
		res.GongFieldValueType = GongFieldValueTypePointer
		if allocatedresourceshape.Part != nil {
			res.valueString = allocatedresourceshape.Part.Name
			res.ids = allocatedresourceshape.Part.GongGetUUID(stage)
		}
	case "Resource":
		res.GongFieldValueType = GongFieldValueTypePointer
		if allocatedresourceshape.Resource != nil {
			res.valueString = allocatedresourceshape.Resource.Name
			res.ids = allocatedresourceshape.Resource.GongGetUUID(stage)
		}
	}
	return
}

func (allocatedsystemshape *AllocatedSystemShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = allocatedsystemshape.Name
	case "Part":
		res.GongFieldValueType = GongFieldValueTypePointer
		if allocatedsystemshape.Part != nil {
			res.valueString = allocatedsystemshape.Part.Name
			res.ids = allocatedsystemshape.Part.GongGetUUID(stage)
		}
	case "System":
		res.GongFieldValueType = GongFieldValueTypePointer
		if allocatedsystemshape.System != nil {
			res.valueString = allocatedsystemshape.System.Name
			res.ids = allocatedsystemshape.System.GongGetUUID(stage)
		}
	}
	return
}

func (controlflow *ControlFlow) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = controlflow.Name
	case "Description":
		res.valueString = controlflow.Description
	case "ComputedPrefix":
		res.valueString = controlflow.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", controlflow.IsExpanded)
		res.valueBool = controlflow.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Start":
		res.GongFieldValueType = GongFieldValueTypePointer
		if controlflow.Start != nil {
			res.valueString = controlflow.Start.Name
			res.ids = controlflow.Start.GongGetUUID(stage)
		}
	case "End":
		res.GongFieldValueType = GongFieldValueTypePointer
		if controlflow.End != nil {
			res.valueString = controlflow.End.Name
			res.ids = controlflow.End.GongGetUUID(stage)
		}
	}
	return
}

func (controlflowshape *ControlFlowShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = controlflowshape.Name
	case "ControlFlow":
		res.GongFieldValueType = GongFieldValueTypePointer
		if controlflowshape.ControlFlow != nil {
			res.valueString = controlflowshape.ControlFlow.Name
			res.ids = controlflowshape.ControlFlow.GongGetUUID(stage)
		}
	case "ParentPartShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if controlflowshape.ParentPartShape != nil {
			res.valueString = controlflowshape.ParentPartShape.Name
			res.ids = controlflowshape.ParentPartShape.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", controlflowshape.StartRatio)
		res.valueFloat = controlflowshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", controlflowshape.EndRatio)
		res.valueFloat = controlflowshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := controlflowshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := controlflowshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", controlflowshape.CornerOffsetRatio)
		res.valueFloat = controlflowshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", controlflowshape.IsHidden)
		res.valueBool = controlflowshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", controlflowshape.IsPresentationOverridden)
		res.valueBool = controlflowshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = controlflowshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", controlflowshape.StrokeWidth)
		res.valueFloat = controlflowshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", controlflowshape.StrokeOpacity)
		res.valueFloat = controlflowshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = controlflowshape.StrokeDashArray
	case "FontSize":
		res.valueString = controlflowshape.FontSize
	case "FontColor":
		res.valueString = controlflowshape.FontColor
	}
	return
}

func (controlpointshape *ControlPointShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = controlpointshape.Name
	case "X_Relative":
		res.valueString = fmt.Sprintf("%f", controlpointshape.X_Relative)
		res.valueFloat = controlpointshape.X_Relative
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y_Relative":
		res.valueString = fmt.Sprintf("%f", controlpointshape.Y_Relative)
		res.valueFloat = controlpointshape.Y_Relative
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsStartShapeTheClosestShape":
		res.valueString = fmt.Sprintf("%t", controlpointshape.IsStartShapeTheClosestShape)
		res.valueBool = controlpointshape.IsStartShapeTheClosestShape
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (data *Data) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = data.Name
	case "Acronym":
		res.valueString = data.Acronym
	case "Description":
		res.valueString = data.Description
	case "SubDatas":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range data.SubDatas {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSubDatasNodeExpanded":
		res.valueString = fmt.Sprintf("%t", data.IsSubDatasNodeExpanded)
		res.valueBool = data.IsSubDatasNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = data.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", data.IsExpanded)
		res.valueBool = data.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SVG_Path":
		res.valueString = data.SVG_Path
	case "InverseAppliedScaling":
		res.valueString = fmt.Sprintf("%f", data.InverseAppliedScaling)
		res.valueFloat = data.InverseAppliedScaling
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IF_to_data_correspondences":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range data.IF_to_data_correspondences {
			if __inst__, ok := GongUnwrapInterface(__raw__); ok {
				if __idx__ > 0 {
					res.valueString += "\n"
					res.ids += ";"
				}
				res.valueString += __inst__.GetName()
				res.ids += __inst__.GongGetUUID(stage)
				__idx__++
			} else if __raw__ != nil {
				if __named__, ok := any(__raw__).(interface{ GetName() string }); ok {
					if __idx__ > 0 {
						res.valueString += "\n"
					}
					res.valueString += __named__.GetName()
					__idx__++
				}
			}
		}
	}
	return
}

func (dataflow *DataFlow) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = dataflow.Name
	case "StartPort":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflow.StartPort != nil {
			res.valueString = dataflow.StartPort.Name
			res.ids = dataflow.StartPort.GongGetUUID(stage)
		}
	case "EndPort":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflow.EndPort != nil {
			res.valueString = dataflow.EndPort.Name
			res.ids = dataflow.EndPort.GongGetUUID(stage)
		}
	case "StartExternalPart":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflow.StartExternalPart != nil {
			res.valueString = dataflow.StartExternalPart.Name
			res.ids = dataflow.StartExternalPart.GongGetUUID(stage)
		}
	case "EndExternalPart":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflow.EndExternalPart != nil {
			res.valueString = dataflow.EndExternalPart.Name
			res.ids = dataflow.EndExternalPart.GongGetUUID(stage)
		}
	case "Datas":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range dataflow.Datas {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Protocol":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflow.Protocol != nil {
			res.valueString = dataflow.Protocol.Name
			res.ids = dataflow.Protocol.GongGetUUID(stage)
		}
	case "Description":
		res.valueString = dataflow.Description
	case "Direction":
		enum := dataflow.Direction
		res.valueString = enum.ToCodeString()
	case "IsDatasNodeExpanded":
		res.valueString = fmt.Sprintf("%t", dataflow.IsDatasNodeExpanded)
		res.valueBool = dataflow.IsDatasNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsProtocolNodeExpanded":
		res.valueString = fmt.Sprintf("%t", dataflow.IsProtocolNodeExpanded)
		res.valueBool = dataflow.IsProtocolNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = dataflow.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", dataflow.IsExpanded)
		res.valueBool = dataflow.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Type":
		enum := dataflow.Type
		res.valueString = enum.ToCodeString()
	}
	return
}

func (dataflowshape *DataFlowShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = dataflowshape.Name
	case "DataFlow":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflowshape.DataFlow != nil {
			res.valueString = dataflowshape.DataFlow.Name
			res.ids = dataflowshape.DataFlow.GongGetUUID(stage)
		}
	case "ParentPartShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflowshape.ParentPartShape != nil {
			res.valueString = dataflowshape.ParentPartShape.Name
			res.ids = dataflowshape.ParentPartShape.GongGetUUID(stage)
		}
	case "StartPortShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflowshape.StartPortShape != nil {
			res.valueString = dataflowshape.StartPortShape.Name
			res.ids = dataflowshape.StartPortShape.GongGetUUID(stage)
		}
	case "EndPortShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if dataflowshape.EndPortShape != nil {
			res.valueString = dataflowshape.EndPortShape.Name
			res.ids = dataflowshape.EndPortShape.GongGetUUID(stage)
		}
	case "IsProtocolNodeExpanded":
		res.valueString = fmt.Sprintf("%t", dataflowshape.IsProtocolNodeExpanded)
		res.valueBool = dataflowshape.IsProtocolNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsOrthogonal":
		res.valueString = fmt.Sprintf("%t", dataflowshape.IsOrthogonal)
		res.valueBool = dataflowshape.IsOrthogonal
		res.GongFieldValueType = GongFieldValueTypeBool
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", dataflowshape.StartRatio)
		res.valueFloat = dataflowshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", dataflowshape.EndRatio)
		res.valueFloat = dataflowshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := dataflowshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := dataflowshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", dataflowshape.CornerOffsetRatio)
		res.valueFloat = dataflowshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", dataflowshape.IsHidden)
		res.valueBool = dataflowshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", dataflowshape.IsPresentationOverridden)
		res.valueBool = dataflowshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = dataflowshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", dataflowshape.StrokeWidth)
		res.valueFloat = dataflowshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", dataflowshape.StrokeOpacity)
		res.valueFloat = dataflowshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = dataflowshape.StrokeDashArray
	case "FontSize":
		res.valueString = dataflowshape.FontSize
	case "FontColor":
		res.valueString = dataflowshape.FontColor
	case "ControlPointShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range dataflowshape.ControlPointShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	}
	return
}

func (datashape *DataShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = datashape.Name
	case "Data":
		res.GongFieldValueType = GongFieldValueTypePointer
		if datashape.Data != nil {
			res.valueString = datashape.Data.Name
			res.ids = datashape.Data.GongGetUUID(stage)
		}
	case "DataFlow":
		res.GongFieldValueType = GongFieldValueTypePointer
		if datashape.DataFlow != nil {
			res.valueString = datashape.DataFlow.Name
			res.ids = datashape.DataFlow.GongGetUUID(stage)
		}
	case "DataFlowShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if datashape.DataFlowShape != nil {
			res.valueString = datashape.DataFlowShape.Name
			res.ids = datashape.DataFlowShape.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", datashape.X)
		res.valueFloat = datashape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", datashape.Y)
		res.valueFloat = datashape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", datashape.Width)
		res.valueFloat = datashape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", datashape.Height)
		res.valueFloat = datashape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", datashape.IsHidden)
		res.valueBool = datashape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", datashape.IsPresentationOverridden)
		res.valueBool = datashape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = datashape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", datashape.FillOpacity)
		res.valueFloat = datashape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = datashape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", datashape.StrokeWidth)
		res.valueFloat = datashape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", datashape.StrokeOpacity)
		res.valueFloat = datashape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = datashape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", datashape.RX)
		res.valueFloat = datashape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = datashape.FontSize
	case "FontWeight":
		res.valueString = datashape.FontWeight
	case "FontColor":
		res.valueString = datashape.FontColor
	}
	return
}

func (diagramlayerstate *DiagramLayerState) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramlayerstate.Name
	case "DiagramStructure":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramlayerstate.DiagramStructure != nil {
			res.valueString = diagramlayerstate.DiagramStructure.Name
			res.ids = diagramlayerstate.DiagramStructure.GongGetUUID(stage)
		}
	case "LayerDefinition":
		res.GongFieldValueType = GongFieldValueTypePointer
		if diagramlayerstate.LayerDefinition != nil {
			res.valueString = diagramlayerstate.LayerDefinition.Name
			res.ids = diagramlayerstate.LayerDefinition.GongGetUUID(stage)
		}
	}
	return
}

func (diagramstructure *DiagramStructure) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = diagramstructure.Name
	case "Description":
		res.valueString = diagramstructure.Description
	case "ComputedPrefix":
		res.valueString = diagramstructure.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsExpanded)
		res.valueBool = diagramstructure.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsChecked":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsChecked)
		res.valueBool = diagramstructure.IsChecked
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsEditable_":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsEditable_)
		res.valueBool = diagramstructure.IsEditable_
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPrefix":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsShowPrefix)
		res.valueBool = diagramstructure.IsShowPrefix
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsShowPivotCorrespondences":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsShowPivotCorrespondences)
		res.valueBool = diagramstructure.IsShowPivotCorrespondences
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DefaultBoxWidth":
		res.valueString = fmt.Sprintf("%f", diagramstructure.DefaultBoxWidth)
		res.valueFloat = diagramstructure.DefaultBoxWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DefaultBoxHeigth":
		res.valueString = fmt.Sprintf("%f", diagramstructure.DefaultBoxHeigth)
		res.valueFloat = diagramstructure.DefaultBoxHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsWithDiscretePorts":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsWithDiscretePorts)
		res.valueBool = diagramstructure.IsWithDiscretePorts
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Width":
		res.valueString = fmt.Sprintf("%f", diagramstructure.Width)
		res.valueFloat = diagramstructure.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", diagramstructure.Height)
		res.valueFloat = diagramstructure.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "System_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.System_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSystemsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsSystemsNodeExpanded)
		res.valueBool = diagramstructure.IsSystemsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SystemsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.SystemsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Part_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.Part_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPartsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsPartsNodeExpanded)
		res.valueBool = diagramstructure.IsPartsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "PartWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.PartWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ExternalPart_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ExternalPart_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsExternalPartsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsExternalPartsNodeExpanded)
		res.valueBool = diagramstructure.IsExternalPartsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ExternalPartWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ExternalPartWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ExternalPartsWhoseOutDataFlowsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ExternalPartsWhoseOutDataFlowsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ExternalPartsWhoseInDataFlowsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ExternalPartsWhoseInDataFlowsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PortsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.PortsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Port_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.Port_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ControlFlowsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ControlFlowsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ControlFlow_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ControlFlow_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataFlowsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.DataFlowsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataFlow_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.DataFlow_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DatasWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.DatasWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Data_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.Data_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataFlowsWhoseDataNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.DataFlowsWhoseDataNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Protocol_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.Protocol_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ProtocolLayer_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.ProtocolLayer_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataFlowsWhoseProtocolNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.DataFlowsWhoseProtocolNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AllocatedResourcesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.AllocatedResourcesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AllocatedResourceShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.AllocatedResourceShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AllocatedSystemesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.AllocatedSystemesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "AllocatedSystemShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.AllocatedSystemShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Note_Shapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.Note_Shapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NotesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.NotesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNotesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", diagramstructure.IsNotesNodeExpanded)
		res.valueBool = diagramstructure.IsNotesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NotePortShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.NotePortShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NotePartShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.NotePartShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NoteDataFlowShapes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range diagramstructure.NoteDataFlowShapes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	}
	return
}

func (externalpartshape *ExternalPartShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = externalpartshape.Name
	case "Part":
		res.GongFieldValueType = GongFieldValueTypePointer
		if externalpartshape.Part != nil {
			res.valueString = externalpartshape.Part.Name
			res.ids = externalpartshape.Part.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", externalpartshape.IsExpanded)
		res.valueBool = externalpartshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", externalpartshape.X)
		res.valueFloat = externalpartshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", externalpartshape.Y)
		res.valueFloat = externalpartshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", externalpartshape.Width)
		res.valueFloat = externalpartshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", externalpartshape.Height)
		res.valueFloat = externalpartshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", externalpartshape.IsHidden)
		res.valueBool = externalpartshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", externalpartshape.IsPresentationOverridden)
		res.valueBool = externalpartshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = externalpartshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", externalpartshape.FillOpacity)
		res.valueFloat = externalpartshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = externalpartshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", externalpartshape.StrokeWidth)
		res.valueFloat = externalpartshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", externalpartshape.StrokeOpacity)
		res.valueFloat = externalpartshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = externalpartshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", externalpartshape.RX)
		res.valueFloat = externalpartshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = externalpartshape.FontSize
	case "FontWeight":
		res.valueString = externalpartshape.FontWeight
	case "FontColor":
		res.valueString = externalpartshape.FontColor
	case "TailHeigth":
		res.valueString = fmt.Sprintf("%f", externalpartshape.TailHeigth)
		res.valueFloat = externalpartshape.TailHeigth
		res.GongFieldValueType = GongFieldValueTypeFloat
	}
	return
}

func (layerdefinition *LayerDefinition) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = layerdefinition.Name
	case "Query":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range layerdefinition.Query {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	}
	return
}

func (library *Library) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = library.Name
	case "Description":
		res.valueString = library.Description
	case "ComputedPrefix":
		res.valueString = library.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsExpanded)
		res.valueBool = library.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsRootLibrary":
		res.valueString = fmt.Sprintf("%t", library.IsRootLibrary)
		res.valueBool = library.IsRootLibrary
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPortAndDataFlowNamesAutoGenerated":
		res.valueString = fmt.Sprintf("%t", library.IsPortAndDataFlowNamesAutoGenerated)
		res.valueBool = library.IsPortAndDataFlowNamesAutoGenerated
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPortAndDataFlowProtocolConsistencyRelaxed":
		res.valueString = fmt.Sprintf("%t", library.IsPortAndDataFlowProtocolConsistencyRelaxed)
		res.valueBool = library.IsPortAndDataFlowProtocolConsistencyRelaxed
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubLibraries":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SubLibraries {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSubLibrariesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSubLibrariesNodeExpanded)
		res.valueBool = library.IsSubLibrariesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubLibrariesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SubLibrariesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "NbPixPerCharacter":
		res.valueString = fmt.Sprintf("%f", library.NbPixPerCharacter)
		res.valueFloat = library.NbPixPerCharacter
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "LogoSVGFile":
		res.valueString = library.LogoSVGFile
	case "RootSystemes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootSystemes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSystemesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsSystemesNodeExpanded)
		res.valueBool = library.IsSystemesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SystemsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.SystemsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootDataFlows":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootDataFlows {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDataFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsDataFlowsNodeExpanded)
		res.valueBool = library.IsDataFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DataFlowsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DataFlowsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootDatas":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootDatas {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDatasNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsDatasNodeExpanded)
		res.valueBool = library.IsDatasNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DatasWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.DatasWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootProtocols":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootProtocols {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsProtocolsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsProtocolsNodeExpanded)
		res.valueBool = library.IsProtocolsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ProtocolsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ProtocolsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootProtocolLayers":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootProtocolLayers {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsProtocolLayersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsProtocolLayersNodeExpanded)
		res.valueBool = library.IsProtocolLayersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ProtocolLayersWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ProtocolLayersWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootResources":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootResources {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsResourcesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsResourcesNodeExpanded)
		res.valueBool = library.IsResourcesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ResourcesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.ResourcesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PartsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.PartsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "RootNotes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.RootNotes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsNotesNodeExpanded":
		res.valueString = fmt.Sprintf("%t", library.IsNotesNodeExpanded)
		res.valueBool = library.IsNotesNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "NotesWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range library.NotesWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsExpandedTmp":
		res.valueString = fmt.Sprintf("%t", library.IsExpandedTmp)
		res.valueBool = library.IsExpandedTmp
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (note *Note) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = note.Name
	case "Description":
		res.valueString = note.Description
	case "ComputedPrefix":
		res.valueString = note.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsExpanded)
		res.valueBool = note.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPartsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsPartsNodeExpanded)
		res.valueBool = note.IsPartsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Parts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Parts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsPortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsPortsNodeExpanded)
		res.valueBool = note.IsPortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Ports":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.Ports {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDataFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", note.IsDataFlowsNodeExpanded)
		res.valueBool = note.IsDataFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "DataFlows":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range note.DataFlows {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	}
	return
}

func (notedataflowshape *NoteDataFlowShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = notedataflowshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notedataflowshape.Note != nil {
			res.valueString = notedataflowshape.Note.Name
			res.ids = notedataflowshape.Note.GongGetUUID(stage)
		}
	case "DataFlow":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notedataflowshape.DataFlow != nil {
			res.valueString = notedataflowshape.DataFlow.Name
			res.ids = notedataflowshape.DataFlow.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", notedataflowshape.StartRatio)
		res.valueFloat = notedataflowshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", notedataflowshape.EndRatio)
		res.valueFloat = notedataflowshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := notedataflowshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := notedataflowshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", notedataflowshape.CornerOffsetRatio)
		res.valueFloat = notedataflowshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", notedataflowshape.IsHidden)
		res.valueBool = notedataflowshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", notedataflowshape.IsPresentationOverridden)
		res.valueBool = notedataflowshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = notedataflowshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", notedataflowshape.StrokeWidth)
		res.valueFloat = notedataflowshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", notedataflowshape.StrokeOpacity)
		res.valueFloat = notedataflowshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = notedataflowshape.StrokeDashArray
	case "FontSize":
		res.valueString = notedataflowshape.FontSize
	case "FontColor":
		res.valueString = notedataflowshape.FontColor
	}
	return
}

func (notepartshape *NotePartShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = notepartshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notepartshape.Note != nil {
			res.valueString = notepartshape.Note.Name
			res.ids = notepartshape.Note.GongGetUUID(stage)
		}
	case "Part":
		res.GongFieldValueType = GongFieldValueTypePointer
		if notepartshape.Part != nil {
			res.valueString = notepartshape.Part.Name
			res.ids = notepartshape.Part.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", notepartshape.StartRatio)
		res.valueFloat = notepartshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", notepartshape.EndRatio)
		res.valueFloat = notepartshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := notepartshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := notepartshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", notepartshape.CornerOffsetRatio)
		res.valueFloat = notepartshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", notepartshape.IsHidden)
		res.valueBool = notepartshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", notepartshape.IsPresentationOverridden)
		res.valueBool = notepartshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = notepartshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", notepartshape.StrokeWidth)
		res.valueFloat = notepartshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", notepartshape.StrokeOpacity)
		res.valueFloat = notepartshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = notepartshape.StrokeDashArray
	case "FontSize":
		res.valueString = notepartshape.FontSize
	case "FontColor":
		res.valueString = notepartshape.FontColor
	}
	return
}

func (noteportshape *NotePortShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteportshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteportshape.Note != nil {
			res.valueString = noteportshape.Note.Name
			res.ids = noteportshape.Note.GongGetUUID(stage)
		}
	case "Port":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteportshape.Port != nil {
			res.valueString = noteportshape.Port.Name
			res.ids = noteportshape.Port.GongGetUUID(stage)
		}
	case "StartRatio":
		res.valueString = fmt.Sprintf("%f", noteportshape.StartRatio)
		res.valueFloat = noteportshape.StartRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "EndRatio":
		res.valueString = fmt.Sprintf("%f", noteportshape.EndRatio)
		res.valueFloat = noteportshape.EndRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StartOrientation":
		enum := noteportshape.StartOrientation
		res.valueString = enum.ToCodeString()
	case "EndOrientation":
		enum := noteportshape.EndOrientation
		res.valueString = enum.ToCodeString()
	case "CornerOffsetRatio":
		res.valueString = fmt.Sprintf("%f", noteportshape.CornerOffsetRatio)
		res.valueFloat = noteportshape.CornerOffsetRatio
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteportshape.IsHidden)
		res.valueBool = noteportshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteportshape.IsPresentationOverridden)
		res.valueBool = noteportshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Stroke":
		res.valueString = noteportshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteportshape.StrokeWidth)
		res.valueFloat = noteportshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteportshape.StrokeOpacity)
		res.valueFloat = noteportshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteportshape.StrokeDashArray
	case "FontSize":
		res.valueString = noteportshape.FontSize
	case "FontColor":
		res.valueString = noteportshape.FontColor
	}
	return
}

func (noteshape *NoteShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = noteshape.Name
	case "Note":
		res.GongFieldValueType = GongFieldValueTypePointer
		if noteshape.Note != nil {
			res.valueString = noteshape.Note.Name
			res.ids = noteshape.Note.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", noteshape.X)
		res.valueFloat = noteshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", noteshape.Y)
		res.valueFloat = noteshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", noteshape.Width)
		res.valueFloat = noteshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", noteshape.Height)
		res.valueFloat = noteshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", noteshape.IsHidden)
		res.valueBool = noteshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", noteshape.IsPresentationOverridden)
		res.valueBool = noteshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = noteshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", noteshape.FillOpacity)
		res.valueFloat = noteshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = noteshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", noteshape.StrokeWidth)
		res.valueFloat = noteshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", noteshape.StrokeOpacity)
		res.valueFloat = noteshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = noteshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", noteshape.RX)
		res.valueFloat = noteshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = noteshape.FontSize
	case "FontWeight":
		res.valueString = noteshape.FontWeight
	case "FontColor":
		res.valueString = noteshape.FontColor
	}
	return
}

func (part *Part) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = part.Name
	case "Description":
		res.valueString = part.Description
	case "Ports":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.Ports {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Type":
		res.GongFieldValueType = GongFieldValueTypePointer
		if part.Type != nil {
			res.valueString = part.Type.Name
			res.ids = part.Type.GongGetUUID(stage)
		}
	case "IsControlFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", part.IsControlFlowsNodeExpanded)
		res.valueBool = part.IsControlFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ControlFlows":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.ControlFlows {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PortWhoseOutControlFlowsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.PortWhoseOutControlFlowsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PortWhoseInControlFlowsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.PortWhoseInControlFlowsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDataFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", part.IsDataFlowsNodeExpanded)
		res.valueBool = part.IsDataFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "PortWhoseOutDataFlowsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.PortWhoseOutDataFlowsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PortWhoseInDataFlowsNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.PortWhoseInDataFlowsNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PartAnchoredPath":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range part.PartAnchoredPath {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = part.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", part.IsExpanded)
		res.valueBool = part.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", part.IsPortsNodeExpanded)
		res.valueBool = part.IsPortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsTypePartsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", part.IsTypePartsNodeExpanded)
		res.valueBool = part.IsTypePartsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsTypeDataFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", part.IsTypeDataFlowsNodeExpanded)
		res.valueBool = part.IsTypeDataFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IF_to_allocations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range part.IF_to_allocations {
			if __inst__, ok := GongUnwrapInterface(__raw__); ok {
				if __idx__ > 0 {
					res.valueString += "\n"
					res.ids += ";"
				}
				res.valueString += __inst__.GetName()
				res.ids += __inst__.GongGetUUID(stage)
				__idx__++
			} else if __raw__ != nil {
				if __named__, ok := any(__raw__).(interface{ GetName() string }); ok {
					if __idx__ > 0 {
						res.valueString += "\n"
					}
					res.valueString += __named__.GetName()
					__idx__++
				}
			}
		}
	}
	return
}

func (partanchoredpath *PartAnchoredPath) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = partanchoredpath.Name
	case "Definition":
		res.valueString = partanchoredpath.Definition
	case "X_Offset":
		res.valueString = fmt.Sprintf("%f", partanchoredpath.X_Offset)
		res.valueFloat = partanchoredpath.X_Offset
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y_Offset":
		res.valueString = fmt.Sprintf("%f", partanchoredpath.Y_Offset)
		res.valueFloat = partanchoredpath.Y_Offset
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "RectAnchorType":
		enum := partanchoredpath.RectAnchorType
		res.valueString = enum.ToCodeString()
	case "ScalePropotionnally":
		res.valueString = fmt.Sprintf("%t", partanchoredpath.ScalePropotionnally)
		res.valueBool = partanchoredpath.ScalePropotionnally
		res.GongFieldValueType = GongFieldValueTypeBool
	case "AppliedScaling":
		res.valueString = fmt.Sprintf("%f", partanchoredpath.AppliedScaling)
		res.valueFloat = partanchoredpath.AppliedScaling
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Color":
		res.valueString = partanchoredpath.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", partanchoredpath.FillOpacity)
		res.valueFloat = partanchoredpath.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = partanchoredpath.Stroke
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", partanchoredpath.StrokeOpacity)
		res.valueFloat = partanchoredpath.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", partanchoredpath.StrokeWidth)
		res.valueFloat = partanchoredpath.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = partanchoredpath.StrokeDashArray
	case "StrokeDashArrayWhenSelected":
		res.valueString = partanchoredpath.StrokeDashArrayWhenSelected
	case "Transform":
		res.valueString = partanchoredpath.Transform
	}
	return
}

func (partshape *PartShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = partshape.Name
	case "Part":
		res.GongFieldValueType = GongFieldValueTypePointer
		if partshape.Part != nil {
			res.valueString = partshape.Part.Name
			res.ids = partshape.Part.GongGetUUID(stage)
		}
	case "ParentPartShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if partshape.ParentPartShape != nil {
			res.valueString = partshape.ParentPartShape.Name
			res.ids = partshape.ParentPartShape.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", partshape.IsExpanded)
		res.valueBool = partshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPortsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", partshape.IsPortsNodeExpanded)
		res.valueBool = partshape.IsPortsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsControlFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", partshape.IsControlFlowsNodeExpanded)
		res.valueBool = partshape.IsControlFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsTypePartsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", partshape.IsTypePartsNodeExpanded)
		res.valueBool = partshape.IsTypePartsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsTypeDataFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", partshape.IsTypeDataFlowsNodeExpanded)
		res.valueBool = partshape.IsTypeDataFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubPartsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range partshape.SubPartsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PortsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range partshape.PortsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ControlFlowsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range partshape.ControlFlowsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataFlowsWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range partshape.DataFlowsWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", partshape.X)
		res.valueFloat = partshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", partshape.Y)
		res.valueFloat = partshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", partshape.Width)
		res.valueFloat = partshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", partshape.Height)
		res.valueFloat = partshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", partshape.IsHidden)
		res.valueBool = partshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", partshape.IsPresentationOverridden)
		res.valueBool = partshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = partshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", partshape.FillOpacity)
		res.valueFloat = partshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = partshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", partshape.StrokeWidth)
		res.valueFloat = partshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", partshape.StrokeOpacity)
		res.valueFloat = partshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = partshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", partshape.RX)
		res.valueFloat = partshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = partshape.FontSize
	case "FontWeight":
		res.valueString = partshape.FontWeight
	case "FontColor":
		res.valueString = partshape.FontColor
	}
	return
}

func (port *Port) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = port.Name
	case "Description":
		res.valueString = port.Description
	case "Protocol":
		res.GongFieldValueType = GongFieldValueTypePointer
		if port.Protocol != nil {
			res.valueString = port.Protocol.Name
			res.ids = port.Protocol.GongGetUUID(stage)
		}
	case "ComputedPrefix":
		res.valueString = port.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", port.IsExpanded)
		res.valueBool = port.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (portshape *PortShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = portshape.Name
	case "Port":
		res.GongFieldValueType = GongFieldValueTypePointer
		if portshape.Port != nil {
			res.valueString = portshape.Port.Name
			res.ids = portshape.Port.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", portshape.IsExpanded)
		res.valueBool = portshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ParentPartShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if portshape.ParentPartShape != nil {
			res.valueString = portshape.ParentPartShape.Name
			res.ids = portshape.ParentPartShape.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", portshape.X)
		res.valueFloat = portshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", portshape.Y)
		res.valueFloat = portshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", portshape.Width)
		res.valueFloat = portshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", portshape.Height)
		res.valueFloat = portshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", portshape.IsHidden)
		res.valueBool = portshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", portshape.IsPresentationOverridden)
		res.valueBool = portshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = portshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", portshape.FillOpacity)
		res.valueFloat = portshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = portshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", portshape.StrokeWidth)
		res.valueFloat = portshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", portshape.StrokeOpacity)
		res.valueFloat = portshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = portshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", portshape.RX)
		res.valueFloat = portshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = portshape.FontSize
	case "FontWeight":
		res.valueString = portshape.FontWeight
	case "FontColor":
		res.valueString = portshape.FontColor
	}
	return
}

func (protocol *Protocol) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = protocol.Name
	case "Acronym":
		res.valueString = protocol.Acronym
	case "Description":
		res.valueString = protocol.Description
	case "ProtocolLayers":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range protocol.ProtocolLayers {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsProtocolLayersNodeExpanded":
		res.valueString = fmt.Sprintf("%t", protocol.IsProtocolLayersNodeExpanded)
		res.valueBool = protocol.IsProtocolLayersNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ComputedPrefix":
		res.valueString = protocol.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", protocol.IsExpanded)
		res.valueBool = protocol.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (protocollayer *ProtocolLayer) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = protocollayer.Name
	case "Acronym":
		res.valueString = protocollayer.Acronym
	case "Description":
		res.valueString = protocollayer.Description
	case "ComputedPrefix":
		res.valueString = protocollayer.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", protocollayer.IsExpanded)
		res.valueBool = protocollayer.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	}
	return
}

func (protocollayershape *ProtocolLayerShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = protocollayershape.Name
	case "ProtocolLayer":
		res.GongFieldValueType = GongFieldValueTypePointer
		if protocollayershape.ProtocolLayer != nil {
			res.valueString = protocollayershape.ProtocolLayer.Name
			res.ids = protocollayershape.ProtocolLayer.GongGetUUID(stage)
		}
	case "DataFlow":
		res.GongFieldValueType = GongFieldValueTypePointer
		if protocollayershape.DataFlow != nil {
			res.valueString = protocollayershape.DataFlow.Name
			res.ids = protocollayershape.DataFlow.GongGetUUID(stage)
		}
	case "DataFlowShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if protocollayershape.DataFlowShape != nil {
			res.valueString = protocollayershape.DataFlowShape.Name
			res.ids = protocollayershape.DataFlowShape.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", protocollayershape.X)
		res.valueFloat = protocollayershape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", protocollayershape.Y)
		res.valueFloat = protocollayershape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", protocollayershape.Width)
		res.valueFloat = protocollayershape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", protocollayershape.Height)
		res.valueFloat = protocollayershape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", protocollayershape.IsHidden)
		res.valueBool = protocollayershape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", protocollayershape.IsPresentationOverridden)
		res.valueBool = protocollayershape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = protocollayershape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", protocollayershape.FillOpacity)
		res.valueFloat = protocollayershape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = protocollayershape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", protocollayershape.StrokeWidth)
		res.valueFloat = protocollayershape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", protocollayershape.StrokeOpacity)
		res.valueFloat = protocollayershape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = protocollayershape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", protocollayershape.RX)
		res.valueFloat = protocollayershape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = protocollayershape.FontSize
	case "FontWeight":
		res.valueString = protocollayershape.FontWeight
	case "FontColor":
		res.valueString = protocollayershape.FontColor
	}
	return
}

func (protocolshape *ProtocolShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = protocolshape.Name
	case "Protocol":
		res.GongFieldValueType = GongFieldValueTypePointer
		if protocolshape.Protocol != nil {
			res.valueString = protocolshape.Protocol.Name
			res.ids = protocolshape.Protocol.GongGetUUID(stage)
		}
	case "DataFlow":
		res.GongFieldValueType = GongFieldValueTypePointer
		if protocolshape.DataFlow != nil {
			res.valueString = protocolshape.DataFlow.Name
			res.ids = protocolshape.DataFlow.GongGetUUID(stage)
		}
	case "DataFlowShape":
		res.GongFieldValueType = GongFieldValueTypePointer
		if protocolshape.DataFlowShape != nil {
			res.valueString = protocolshape.DataFlowShape.Name
			res.ids = protocolshape.DataFlowShape.GongGetUUID(stage)
		}
	case "X":
		res.valueString = fmt.Sprintf("%f", protocolshape.X)
		res.valueFloat = protocolshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", protocolshape.Y)
		res.valueFloat = protocolshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", protocolshape.Width)
		res.valueFloat = protocolshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", protocolshape.Height)
		res.valueFloat = protocolshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", protocolshape.IsHidden)
		res.valueBool = protocolshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", protocolshape.IsPresentationOverridden)
		res.valueBool = protocolshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = protocolshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", protocolshape.FillOpacity)
		res.valueFloat = protocolshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = protocolshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", protocolshape.StrokeWidth)
		res.valueFloat = protocolshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", protocolshape.StrokeOpacity)
		res.valueFloat = protocolshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = protocolshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", protocolshape.RX)
		res.valueFloat = protocolshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = protocolshape.FontSize
	case "FontWeight":
		res.valueString = protocolshape.FontWeight
	case "FontColor":
		res.valueString = protocolshape.FontColor
	}
	return
}

func (resource *Resource) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = resource.Name
	case "Acronym":
		res.valueString = resource.Acronym
	case "Description":
		res.valueString = resource.Description
	case "ComputedPrefix":
		res.valueString = resource.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", resource.IsExpanded)
		res.valueBool = resource.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SVG_Path":
		res.valueString = resource.SVG_Path
	case "InverseAppliedScaling":
		res.valueString = fmt.Sprintf("%f", resource.InverseAppliedScaling)
		res.valueFloat = resource.InverseAppliedScaling
		res.GongFieldValueType = GongFieldValueTypeFloat
	}
	return
}

func (semantictag *SemanticTag) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = semantictag.Name
	case "Parts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range semantictag.Parts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	}
	return
}

func (system *System) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = system.Name
	case "Description":
		res.valueString = system.Description
	case "ComputedPrefix":
		res.valueString = system.ComputedPrefix
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsExpanded)
		res.valueBool = system.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SVG_Path":
		res.valueString = system.SVG_Path
	case "InverseAppliedScaling":
		res.valueString = fmt.Sprintf("%f", system.InverseAppliedScaling)
		res.valueFloat = system.InverseAppliedScaling
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "DiagramStructures":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.DiagramStructures {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DiagramStructureWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.DiagramStructureWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsSubSystemNodeExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsSubSystemNodeExpanded)
		res.valueBool = system.IsSubSystemNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "SubSystemes":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.SubSystemes {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "Parts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.Parts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "PartWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.PartWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "DataFlows":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.DataFlows {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IsDataFlowsNodeExpanded":
		res.valueString = fmt.Sprintf("%t", system.IsDataFlowsNodeExpanded)
		res.valueBool = system.IsDataFlowsNodeExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "ExternalParts":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.ExternalParts {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "ExternalPartWhoseNodeIsExpanded":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range system.ExternalPartWhoseNodeIsExpanded {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}
	case "IF_to_allocations":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range system.IF_to_allocations {
			if __inst__, ok := GongUnwrapInterface(__raw__); ok {
				if __idx__ > 0 {
					res.valueString += "\n"
					res.ids += ";"
				}
				res.valueString += __inst__.GetName()
				res.ids += __inst__.GongGetUUID(stage)
				__idx__++
			} else if __raw__ != nil {
				if __named__, ok := any(__raw__).(interface{ GetName() string }); ok {
					if __idx__ > 0 {
						res.valueString += "\n"
					}
					res.valueString += __named__.GetName()
					__idx__++
				}
			}
		}
	}
	return
}

func (systemshape *SystemShape) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields
	case "Name":
		res.valueString = systemshape.Name
	case "System":
		res.GongFieldValueType = GongFieldValueTypePointer
		if systemshape.System != nil {
			res.valueString = systemshape.System.Name
			res.ids = systemshape.System.GongGetUUID(stage)
		}
	case "IsExpanded":
		res.valueString = fmt.Sprintf("%t", systemshape.IsExpanded)
		res.valueBool = systemshape.IsExpanded
		res.GongFieldValueType = GongFieldValueTypeBool
	case "X":
		res.valueString = fmt.Sprintf("%f", systemshape.X)
		res.valueFloat = systemshape.X
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Y":
		res.valueString = fmt.Sprintf("%f", systemshape.Y)
		res.valueFloat = systemshape.Y
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Width":
		res.valueString = fmt.Sprintf("%f", systemshape.Width)
		res.valueFloat = systemshape.Width
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Height":
		res.valueString = fmt.Sprintf("%f", systemshape.Height)
		res.valueFloat = systemshape.Height
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "IsHidden":
		res.valueString = fmt.Sprintf("%t", systemshape.IsHidden)
		res.valueBool = systemshape.IsHidden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "IsPresentationOverridden":
		res.valueString = fmt.Sprintf("%t", systemshape.IsPresentationOverridden)
		res.valueBool = systemshape.IsPresentationOverridden
		res.GongFieldValueType = GongFieldValueTypeBool
	case "Color":
		res.valueString = systemshape.Color
	case "FillOpacity":
		res.valueString = fmt.Sprintf("%f", systemshape.FillOpacity)
		res.valueFloat = systemshape.FillOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "Stroke":
		res.valueString = systemshape.Stroke
	case "StrokeWidth":
		res.valueString = fmt.Sprintf("%f", systemshape.StrokeWidth)
		res.valueFloat = systemshape.StrokeWidth
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeOpacity":
		res.valueString = fmt.Sprintf("%f", systemshape.StrokeOpacity)
		res.valueFloat = systemshape.StrokeOpacity
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "StrokeDashArray":
		res.valueString = systemshape.StrokeDashArray
	case "RX":
		res.valueString = fmt.Sprintf("%f", systemshape.RX)
		res.valueFloat = systemshape.RX
		res.GongFieldValueType = GongFieldValueTypeFloat
	case "FontSize":
		res.valueString = systemshape.FontSize
	case "FontWeight":
		res.valueString = systemshape.FontWeight
	case "FontColor":
		res.valueString = systemshape.FontColor
	}
	return
}

func (stage *Stage) GetFieldStringValueFromPointer(instance GongstructIF, fieldName string) (res GongFieldValue) {
	res = instance.GongGetFieldValue(fieldName, stage)
	return
}

func GetFieldStringValueFromPointer(instance GongstructIF, fieldName string, stage *Stage) (res GongFieldValue) {
	return stage.GetFieldStringValueFromPointer(instance, fieldName)
}

// insertion point for generic get gongstruct name
func (allocatedresourceshape *AllocatedResourceShape) GongGetGongstructName() string {
	return "AllocatedResourceShape"
}

func (allocatedsystemshape *AllocatedSystemShape) GongGetGongstructName() string {
	return "AllocatedSystemShape"
}

func (controlflow *ControlFlow) GongGetGongstructName() string {
	return "ControlFlow"
}

func (controlflowshape *ControlFlowShape) GongGetGongstructName() string {
	return "ControlFlowShape"
}

func (controlpointshape *ControlPointShape) GongGetGongstructName() string {
	return "ControlPointShape"
}

func (data *Data) GongGetGongstructName() string {
	return "Data"
}

func (dataflow *DataFlow) GongGetGongstructName() string {
	return "DataFlow"
}

func (dataflowshape *DataFlowShape) GongGetGongstructName() string {
	return "DataFlowShape"
}

func (datashape *DataShape) GongGetGongstructName() string {
	return "DataShape"
}

func (diagramlayerstate *DiagramLayerState) GongGetGongstructName() string {
	return "DiagramLayerState"
}

func (diagramstructure *DiagramStructure) GongGetGongstructName() string {
	return "DiagramStructure"
}

func (externalpartshape *ExternalPartShape) GongGetGongstructName() string {
	return "ExternalPartShape"
}

func (layerdefinition *LayerDefinition) GongGetGongstructName() string {
	return "LayerDefinition"
}

func (library *Library) GongGetGongstructName() string {
	return "Library"
}

func (note *Note) GongGetGongstructName() string {
	return "Note"
}

func (notedataflowshape *NoteDataFlowShape) GongGetGongstructName() string {
	return "NoteDataFlowShape"
}

func (notepartshape *NotePartShape) GongGetGongstructName() string {
	return "NotePartShape"
}

func (noteportshape *NotePortShape) GongGetGongstructName() string {
	return "NotePortShape"
}

func (noteshape *NoteShape) GongGetGongstructName() string {
	return "NoteShape"
}

func (part *Part) GongGetGongstructName() string {
	return "Part"
}

func (partanchoredpath *PartAnchoredPath) GongGetGongstructName() string {
	return "PartAnchoredPath"
}

func (partshape *PartShape) GongGetGongstructName() string {
	return "PartShape"
}

func (port *Port) GongGetGongstructName() string {
	return "Port"
}

func (portshape *PortShape) GongGetGongstructName() string {
	return "PortShape"
}

func (protocol *Protocol) GongGetGongstructName() string {
	return "Protocol"
}

func (protocollayer *ProtocolLayer) GongGetGongstructName() string {
	return "ProtocolLayer"
}

func (protocollayershape *ProtocolLayerShape) GongGetGongstructName() string {
	return "ProtocolLayerShape"
}

func (protocolshape *ProtocolShape) GongGetGongstructName() string {
	return "ProtocolShape"
}

func (resource *Resource) GongGetGongstructName() string {
	return "Resource"
}

func (semantictag *SemanticTag) GongGetGongstructName() string {
	return "SemanticTag"
}

func (system *System) GongGetGongstructName() string {
	return "System"
}

func (systemshape *SystemShape) GongGetGongstructName() string {
	return "SystemShape"
}

func GongGetGongstructNameFromPointer(instance GongstructIF) (res string) {
	res = instance.GongGetGongstructName()
	return
}

func GetGongstructNameFromPointer(instance GongstructIF) (res string) {
	return GongGetGongstructNameFromPointer(instance)
}

func (stage *Stage) ResetMapStrings() {
	// insertion point for generic get gongstruct name
	__gong__rebuildMapString(stage.AllocatedResourceShapes, &stage.AllocatedResourceShapes_mapString)

	__gong__rebuildMapString(stage.AllocatedSystemShapes, &stage.AllocatedSystemShapes_mapString)

	__gong__rebuildMapString(stage.ControlFlows, &stage.ControlFlows_mapString)

	__gong__rebuildMapString(stage.ControlFlowShapes, &stage.ControlFlowShapes_mapString)

	__gong__rebuildMapString(stage.ControlPointShapes, &stage.ControlPointShapes_mapString)

	__gong__rebuildMapString(stage.Datas, &stage.Datas_mapString)

	__gong__rebuildMapString(stage.DataFlows, &stage.DataFlows_mapString)

	__gong__rebuildMapString(stage.DataFlowShapes, &stage.DataFlowShapes_mapString)

	__gong__rebuildMapString(stage.DataShapes, &stage.DataShapes_mapString)

	__gong__rebuildMapString(stage.DiagramLayerStates, &stage.DiagramLayerStates_mapString)

	__gong__rebuildMapString(stage.DiagramStructures, &stage.DiagramStructures_mapString)

	__gong__rebuildMapString(stage.ExternalPartShapes, &stage.ExternalPartShapes_mapString)

	__gong__rebuildMapString(stage.LayerDefinitions, &stage.LayerDefinitions_mapString)

	__gong__rebuildMapString(stage.Librarys, &stage.Librarys_mapString)

	__gong__rebuildMapString(stage.Notes, &stage.Notes_mapString)

	__gong__rebuildMapString(stage.NoteDataFlowShapes, &stage.NoteDataFlowShapes_mapString)

	__gong__rebuildMapString(stage.NotePartShapes, &stage.NotePartShapes_mapString)

	__gong__rebuildMapString(stage.NotePortShapes, &stage.NotePortShapes_mapString)

	__gong__rebuildMapString(stage.NoteShapes, &stage.NoteShapes_mapString)

	__gong__rebuildMapString(stage.Parts, &stage.Parts_mapString)

	__gong__rebuildMapString(stage.PartAnchoredPaths, &stage.PartAnchoredPaths_mapString)

	__gong__rebuildMapString(stage.PartShapes, &stage.PartShapes_mapString)

	__gong__rebuildMapString(stage.Ports, &stage.Ports_mapString)

	__gong__rebuildMapString(stage.PortShapes, &stage.PortShapes_mapString)

	__gong__rebuildMapString(stage.Protocols, &stage.Protocols_mapString)

	__gong__rebuildMapString(stage.ProtocolLayers, &stage.ProtocolLayers_mapString)

	__gong__rebuildMapString(stage.ProtocolLayerShapes, &stage.ProtocolLayerShapes_mapString)

	__gong__rebuildMapString(stage.ProtocolShapes, &stage.ProtocolShapes_mapString)

	__gong__rebuildMapString(stage.Resources, &stage.Resources_mapString)

	__gong__rebuildMapString(stage.SemanticTags, &stage.SemanticTags_mapString)

	__gong__rebuildMapString(stage.Systems, &stage.Systems_mapString)

	__gong__rebuildMapString(stage.SystemShapes, &stage.SystemShapes_mapString)

	// end of insertion point for generic get gongstruct name
}

// Last line of the template

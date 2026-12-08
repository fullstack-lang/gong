// generated code - do not edit
package models

import (
	"fmt"
	"slices"
)

// IsStaged is the Stage method checking if a gongstruct instance is staged.
func (stage *Stage) IsStaged(instance GongstructIF) (ok bool) {
	if instance != nil {
		return instance.GongIsStaged(stage)
	}
	return false
}

// insertion point for stage per struct
func (allocatedprocessshape *AllocatedProcessShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.AllocatedProcessShapes[allocatedprocessshape]
	return ok
}

func (allocatedresourceshape *AllocatedResourceShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.AllocatedResourceShapes[allocatedresourceshape]
	return ok
}

func (controlflow *ControlFlow) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ControlFlows[controlflow]
	return ok
}

func (controlflowshape *ControlFlowShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ControlFlowShapes[controlflowshape]
	return ok
}

func (data *Data) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Datas[data]
	return ok
}

func (dataflow *DataFlow) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataFlows[dataflow]
	return ok
}

func (dataflowshape *DataFlowShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataFlowShapes[dataflowshape]
	return ok
}

func (datashape *DataShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataShapes[datashape]
	return ok
}

func (datastore *DataStore) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataStores[datastore]
	return ok
}

func (datastoreshape *DataStoreShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataStoreShapes[datastoreshape]
	return ok
}

func (diagramprocess *DiagramProcess) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramProcesss[diagramprocess]
	return ok
}

func (externalparticipant *ExternalParticipant) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ExternalParticipants[externalparticipant]
	return ok
}

func (externalparticipantshape *ExternalParticipantShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ExternalParticipantShapes[externalparticipantshape]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

func (note *Note) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Notes[note]
	return ok
}

func (notecontrolflowshape *NoteControlFlowShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.NoteControlFlowShapes[notecontrolflowshape]
	return ok
}

func (notedataflowshape *NoteDataFlowShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.NoteDataFlowShapes[notedataflowshape]
	return ok
}

func (noteshape *NoteShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.NoteShapes[noteshape]
	return ok
}

func (notetaskshape *NoteTaskShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.NoteTaskShapes[notetaskshape]
	return ok
}

func (participant *Participant) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Participants[participant]
	return ok
}

func (participantshape *ParticipantShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ParticipantShapes[participantshape]
	return ok
}

func (process *Process) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Processs[process]
	return ok
}

func (processshape *ProcessShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ProcessShapes[processshape]
	return ok
}

func (resource *Resource) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Resources[resource]
	return ok
}

func (task *Task) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Tasks[task]
	return ok
}

func (taskshape *TaskShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.TaskShapes[taskshape]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (allocatedprocessshape *AllocatedProcessShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(allocatedprocessshape) {
		return
	}

	allocatedprocessshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if allocatedprocessshape.ExternalParticipant != nil {
		stage.StageBranch(allocatedprocessshape.ExternalParticipant)
	}
	if allocatedprocessshape.Process != nil {
		stage.StageBranch(allocatedprocessshape.Process)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (allocatedresourceshape *AllocatedResourceShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(allocatedresourceshape) {
		return
	}

	allocatedresourceshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if allocatedresourceshape.Participant != nil {
		stage.StageBranch(allocatedresourceshape.Participant)
	}
	if allocatedresourceshape.ExternalParticipant != nil {
		stage.StageBranch(allocatedresourceshape.ExternalParticipant)
	}
	if allocatedresourceshape.Resource != nil {
		stage.StageBranch(allocatedresourceshape.Resource)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (controlflow *ControlFlow) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(controlflow) {
		return
	}

	controlflow.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if controlflow.Start != nil {
		stage.StageBranch(controlflow.Start)
	}
	if controlflow.End != nil {
		stage.StageBranch(controlflow.End)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range controlflow.Datas {
		stage.StageBranch(_data)
	}

}

func (controlflowshape *ControlFlowShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(controlflowshape) {
		return
	}

	controlflowshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if controlflowshape.ControlFlow != nil {
		stage.StageBranch(controlflowshape.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (data *Data) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(data) {
		return
	}

	data.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range data.SubDatas {
		stage.StageBranch(_data)
	}

}

func (dataflow *DataFlow) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(dataflow) {
		return
	}

	dataflow.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if dataflow.StartTask != nil {
		stage.StageBranch(dataflow.StartTask)
	}
	if dataflow.EndTask != nil {
		stage.StageBranch(dataflow.EndTask)
	}
	if dataflow.StartParticipant != nil {
		stage.StageBranch(dataflow.StartParticipant)
	}
	if dataflow.EndParticipant != nil {
		stage.StageBranch(dataflow.EndParticipant)
	}
	if dataflow.StartDataStore != nil {
		stage.StageBranch(dataflow.StartDataStore)
	}
	if dataflow.EndDataStore != nil {
		stage.StageBranch(dataflow.EndDataStore)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range dataflow.Datas {
		stage.StageBranch(_data)
	}

}

func (dataflowshape *DataFlowShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(dataflowshape) {
		return
	}

	dataflowshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if dataflowshape.DataFlow != nil {
		stage.StageBranch(dataflowshape.DataFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (datashape *DataShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(datashape) {
		return
	}

	datashape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if datashape.Data != nil {
		stage.StageBranch(datashape.Data)
	}
	if datashape.DataFlow != nil {
		stage.StageBranch(datashape.DataFlow)
	}
	if datashape.ControlFlow != nil {
		stage.StageBranch(datashape.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (datastore *DataStore) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(datastore) {
		return
	}

	datastore.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _datastore := range datastore.SubDataStores {
		stage.StageBranch(_datastore)
	}
	for _, _data := range datastore.Datas {
		stage.StageBranch(_data)
	}

}

func (datastoreshape *DataStoreShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(datastoreshape) {
		return
	}

	datastoreshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if datastoreshape.DataStore != nil {
		stage.StageBranch(datastoreshape.DataStore)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagramprocess *DiagramProcess) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramprocess) {
		return
	}

	diagramprocess.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _processshape := range diagramprocess.Process_Shapes {
		stage.StageBranch(_processshape)
	}
	for _, _process := range diagramprocess.ProcesssWhoseNodeIsExpanded {
		stage.StageBranch(_process)
	}
	for _, _participantshape := range diagramprocess.Participant_Shapes {
		stage.StageBranch(_participantshape)
	}
	for _, _participant := range diagramprocess.ParticipantWhoseNodeIsExpanded {
		stage.StageBranch(_participant)
	}
	for _, _externalparticipantshape := range diagramprocess.ExternalParticipant_Shapes {
		stage.StageBranch(_externalparticipantshape)
	}
	for _, _externalparticipant := range diagramprocess.ExternalParticipantWhoseNodeIsExpanded {
		stage.StageBranch(_externalparticipant)
	}
	for _, _externalparticipant := range diagramprocess.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
		stage.StageBranch(_externalparticipant)
	}
	for _, _externalparticipant := range diagramprocess.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
		stage.StageBranch(_externalparticipant)
	}
	for _, _task := range diagramprocess.TasksWhoseNodeIsExpanded {
		stage.StageBranch(_task)
	}
	for _, _taskshape := range diagramprocess.Task_Shapes {
		stage.StageBranch(_taskshape)
	}
	for _, _controlflow := range diagramprocess.ControlFlowsWhoseNodeIsExpanded {
		stage.StageBranch(_controlflow)
	}
	for _, _controlflowshape := range diagramprocess.ControlFlow_Shapes {
		stage.StageBranch(_controlflowshape)
	}
	for _, _dataflow := range diagramprocess.DataFlowsWhoseNodeIsExpanded {
		stage.StageBranch(_dataflow)
	}
	for _, _dataflowshape := range diagramprocess.DataFlow_Shapes {
		stage.StageBranch(_dataflowshape)
	}
	for _, _data := range diagramprocess.DatasWhoseNodeIsExpanded {
		stage.StageBranch(_data)
	}
	for _, _datashape := range diagramprocess.Data_Shapes {
		stage.StageBranch(_datashape)
	}
	for _, _dataflow := range diagramprocess.DataFlowsWhoseDataNodeIsExpanded {
		stage.StageBranch(_dataflow)
	}
	for _, _controlflow := range diagramprocess.ControlFlowsWhoseDataNodeIsExpanded {
		stage.StageBranch(_controlflow)
	}
	for _, _datastoreshape := range diagramprocess.DataStore_Shapes {
		stage.StageBranch(_datastoreshape)
	}
	for _, _datastore := range diagramprocess.DataStoresWhoseNodeIsExpanded {
		stage.StageBranch(_datastore)
	}
	for _, _datastore := range diagramprocess.DataStoresWhoseOutDataFlowsNodeIsExpanded {
		stage.StageBranch(_datastore)
	}
	for _, _datastore := range diagramprocess.DataStoresWhoseInDataFlowsNodeIsExpanded {
		stage.StageBranch(_datastore)
	}
	for _, _resource := range diagramprocess.AllocatedResourcesWhoseNodeIsExpanded {
		stage.StageBranch(_resource)
	}
	for _, _allocatedresourceshape := range diagramprocess.AllocatedResourceShapes {
		stage.StageBranch(_allocatedresourceshape)
	}
	for _, _process := range diagramprocess.AllocatedProcessesWhoseNodeIsExpanded {
		stage.StageBranch(_process)
	}
	for _, _allocatedprocessshape := range diagramprocess.AllocatedProcessShapes {
		stage.StageBranch(_allocatedprocessshape)
	}
	for _, _noteshape := range diagramprocess.Note_Shapes {
		stage.StageBranch(_noteshape)
	}
	for _, _note := range diagramprocess.NotesWhoseNodeIsExpanded {
		stage.StageBranch(_note)
	}
	for _, _notetaskshape := range diagramprocess.NoteTaskShapes {
		stage.StageBranch(_notetaskshape)
	}
	for _, _notedataflowshape := range diagramprocess.NoteDataFlowShapes {
		stage.StageBranch(_notedataflowshape)
	}
	for _, _notecontrolflowshape := range diagramprocess.NoteControlFlowShapes {
		stage.StageBranch(_notecontrolflowshape)
	}

}

func (externalparticipant *ExternalParticipant) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(externalparticipant) {
		return
	}

	externalparticipant.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range externalparticipant.Resources {
		stage.StageBranch(_resource)
	}
	for _, _process := range externalparticipant.Processes {
		stage.StageBranch(_process)
	}

}

func (externalparticipantshape *ExternalParticipantShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(externalparticipantshape) {
		return
	}

	externalparticipantshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if externalparticipantshape.ExternalParticipant != nil {
		stage.StageBranch(externalparticipantshape.ExternalParticipant)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (library *Library) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(library) {
		return
	}

	library.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.StageBranch(_library)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.StageBranch(_library)
	}
	for _, _process := range library.RootProcesses {
		stage.StageBranch(_process)
	}
	for _, _process := range library.ProcesssWhoseNodeIsExpanded {
		stage.StageBranch(_process)
	}
	for _, _dataflow := range library.RootDataFlows {
		stage.StageBranch(_dataflow)
	}
	for _, _dataflow := range library.DataFlowsWhoseNodeIsExpanded {
		stage.StageBranch(_dataflow)
	}
	for _, _controlflow := range library.ControlFlowsWhoseNodeIsExpanded {
		stage.StageBranch(_controlflow)
	}
	for _, _data := range library.RootDatas {
		stage.StageBranch(_data)
	}
	for _, _data := range library.DatasWhoseNodeIsExpanded {
		stage.StageBranch(_data)
	}
	for _, _datastore := range library.RootDataStores {
		stage.StageBranch(_datastore)
	}
	for _, _datastore := range library.DataStoresWhoseNodeIsExpanded {
		stage.StageBranch(_datastore)
	}
	for _, _resource := range library.RootResources {
		stage.StageBranch(_resource)
	}
	for _, _resource := range library.ResourcesWhoseNodeIsExpanded {
		stage.StageBranch(_resource)
	}
	for _, _participant := range library.ParticipantsWhoseNodeIsExpanded {
		stage.StageBranch(_participant)
	}
	for _, _externalparticipant := range library.ExternalParticipantsWhoseNodeIsExpanded {
		stage.StageBranch(_externalparticipant)
	}
	for _, _note := range library.RootNotes {
		stage.StageBranch(_note)
	}
	for _, _note := range library.NotesWhoseNodeIsExpanded {
		stage.StageBranch(_note)
	}

}

func (note *Note) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(note) {
		return
	}

	note.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _task := range note.Tasks {
		stage.StageBranch(_task)
	}
	for _, _dataflow := range note.DataFlows {
		stage.StageBranch(_dataflow)
	}
	for _, _controlflow := range note.ControlFlows {
		stage.StageBranch(_controlflow)
	}

}

func (notecontrolflowshape *NoteControlFlowShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(notecontrolflowshape) {
		return
	}

	notecontrolflowshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if notecontrolflowshape.Note != nil {
		stage.StageBranch(notecontrolflowshape.Note)
	}
	if notecontrolflowshape.ControlFlow != nil {
		stage.StageBranch(notecontrolflowshape.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (notedataflowshape *NoteDataFlowShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(notedataflowshape) {
		return
	}

	notedataflowshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if notedataflowshape.Note != nil {
		stage.StageBranch(notedataflowshape.Note)
	}
	if notedataflowshape.DataFlow != nil {
		stage.StageBranch(notedataflowshape.DataFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (noteshape *NoteShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(noteshape) {
		return
	}

	noteshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if noteshape.Note != nil {
		stage.StageBranch(noteshape.Note)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (notetaskshape *NoteTaskShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(notetaskshape) {
		return
	}

	notetaskshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if notetaskshape.Note != nil {
		stage.StageBranch(notetaskshape.Note)
	}
	if notetaskshape.Task != nil {
		stage.StageBranch(notetaskshape.Task)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (participant *Participant) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(participant) {
		return
	}

	participant.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range participant.Resources {
		stage.StageBranch(_resource)
	}
	for _, _task := range participant.Tasks {
		stage.StageBranch(_task)
	}
	for _, _controlflow := range participant.ControlFlows {
		stage.StageBranch(_controlflow)
	}
	for _, _task := range participant.TaskWhoseOutControlFlowsNodeIsExpanded {
		stage.StageBranch(_task)
	}
	for _, _task := range participant.TaskWhoseInControlFlowsNodeIsExpanded {
		stage.StageBranch(_task)
	}
	for _, _task := range participant.TaskWhoseOutDataFlowsNodeIsExpanded {
		stage.StageBranch(_task)
	}
	for _, _task := range participant.TaskWhoseInDataFlowsNodeIsExpanded {
		stage.StageBranch(_task)
	}

}

func (participantshape *ParticipantShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(participantshape) {
		return
	}

	participantshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if participantshape.Participant != nil {
		stage.StageBranch(participantshape.Participant)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (process *Process) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(process) {
		return
	}

	process.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _diagramprocess := range process.DiagramProcesss {
		stage.StageBranch(_diagramprocess)
	}
	for _, _diagramprocess := range process.DiagramProcessWhoseNodeIsExpanded {
		stage.StageBranch(_diagramprocess)
	}
	for _, _process := range process.SubProcesses {
		stage.StageBranch(_process)
	}
	for _, _participant := range process.Participants {
		stage.StageBranch(_participant)
	}
	for _, _participant := range process.ParticipantWhoseNodeIsExpanded {
		stage.StageBranch(_participant)
	}
	for _, _dataflow := range process.DataFlows {
		stage.StageBranch(_dataflow)
	}
	for _, _externalparticipant := range process.ExternalParticipants {
		stage.StageBranch(_externalparticipant)
	}
	for _, _externalparticipant := range process.ExternalParticipantWhoseNodeIsExpanded {
		stage.StageBranch(_externalparticipant)
	}

}

func (processshape *ProcessShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(processshape) {
		return
	}

	processshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if processshape.Process != nil {
		stage.StageBranch(processshape.Process)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (resource *Resource) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(resource) {
		return
	}

	resource.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range resource.SubResources {
		stage.StageBranch(_resource)
	}

}

func (task *Task) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(task) {
		return
	}

	task.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if task.Type != nil {
		stage.StageBranch(task.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (taskshape *TaskShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(taskshape) {
		return
	}

	taskshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if taskshape.Task != nil {
		stage.StageBranch(taskshape.Task)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// GongCopyBranch stages instance and apply GongCopyBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the instance
//
// the algorithm stops along the course of graph if a vertex is already staged
func GongCopyBranch[Type Gongstruct](from *Type) (to *Type) {

	mapOrigCopy := make(map[any]any)
	_ = mapOrigCopy

	switch fromT := any(from).(type) {
	// insertion point for stage branch
	case *AllocatedProcessShape:
		toT := GongCopyBranchAllocatedProcessShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *AllocatedResourceShape:
		toT := GongCopyBranchAllocatedResourceShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ControlFlow:
		toT := GongCopyBranchControlFlow(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ControlFlowShape:
		toT := GongCopyBranchControlFlowShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Data:
		toT := GongCopyBranchData(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataFlow:
		toT := GongCopyBranchDataFlow(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataFlowShape:
		toT := GongCopyBranchDataFlowShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataShape:
		toT := GongCopyBranchDataShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataStore:
		toT := GongCopyBranchDataStore(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataStoreShape:
		toT := GongCopyBranchDataStoreShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramProcess:
		toT := GongCopyBranchDiagramProcess(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ExternalParticipant:
		toT := GongCopyBranchExternalParticipant(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ExternalParticipantShape:
		toT := GongCopyBranchExternalParticipantShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Note:
		toT := GongCopyBranchNote(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *NoteControlFlowShape:
		toT := GongCopyBranchNoteControlFlowShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *NoteDataFlowShape:
		toT := GongCopyBranchNoteDataFlowShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *NoteShape:
		toT := GongCopyBranchNoteShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *NoteTaskShape:
		toT := GongCopyBranchNoteTaskShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Participant:
		toT := GongCopyBranchParticipant(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ParticipantShape:
		toT := GongCopyBranchParticipantShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Process:
		toT := GongCopyBranchProcess(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ProcessShape:
		toT := GongCopyBranchProcessShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Resource:
		toT := GongCopyBranchResource(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Task:
		toT := GongCopyBranchTask(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *TaskShape:
		toT := GongCopyBranchTaskShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchAllocatedProcessShape(mapOrigCopy map[any]any, allocatedprocessshapeFrom *AllocatedProcessShape) (allocatedprocessshapeTo *AllocatedProcessShape) {
	var alreadyCopied bool
	allocatedprocessshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, allocatedprocessshapeFrom)
	if alreadyCopied {
		return
	}
	allocatedprocessshapeFrom.GongCopyBasicFields(allocatedprocessshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if allocatedprocessshapeFrom.ExternalParticipant != nil {
		allocatedprocessshapeTo.ExternalParticipant = GongCopyBranchExternalParticipant(mapOrigCopy, allocatedprocessshapeFrom.ExternalParticipant)
	}
	if allocatedprocessshapeFrom.Process != nil {
		allocatedprocessshapeTo.Process = GongCopyBranchProcess(mapOrigCopy, allocatedprocessshapeFrom.Process)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchAllocatedResourceShape(mapOrigCopy map[any]any, allocatedresourceshapeFrom *AllocatedResourceShape) (allocatedresourceshapeTo *AllocatedResourceShape) {
	var alreadyCopied bool
	allocatedresourceshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, allocatedresourceshapeFrom)
	if alreadyCopied {
		return
	}
	allocatedresourceshapeFrom.GongCopyBasicFields(allocatedresourceshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if allocatedresourceshapeFrom.Participant != nil {
		allocatedresourceshapeTo.Participant = GongCopyBranchParticipant(mapOrigCopy, allocatedresourceshapeFrom.Participant)
	}
	if allocatedresourceshapeFrom.ExternalParticipant != nil {
		allocatedresourceshapeTo.ExternalParticipant = GongCopyBranchExternalParticipant(mapOrigCopy, allocatedresourceshapeFrom.ExternalParticipant)
	}
	if allocatedresourceshapeFrom.Resource != nil {
		allocatedresourceshapeTo.Resource = GongCopyBranchResource(mapOrigCopy, allocatedresourceshapeFrom.Resource)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchControlFlow(mapOrigCopy map[any]any, controlflowFrom *ControlFlow) (controlflowTo *ControlFlow) {
	var alreadyCopied bool
	controlflowTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, controlflowFrom)
	if alreadyCopied {
		return
	}
	controlflowFrom.GongCopyBasicFields(controlflowTo)

	//insertion point for the staging of instances referenced by pointers
	if controlflowFrom.Start != nil {
		controlflowTo.Start = GongCopyBranchTask(mapOrigCopy, controlflowFrom.Start)
	}
	if controlflowFrom.End != nil {
		controlflowTo.End = GongCopyBranchTask(mapOrigCopy, controlflowFrom.End)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range controlflowFrom.Datas {
		controlflowTo.Datas = append(controlflowTo.Datas, GongCopyBranchData(mapOrigCopy, _data))
	}

	return
}

func GongCopyBranchControlFlowShape(mapOrigCopy map[any]any, controlflowshapeFrom *ControlFlowShape) (controlflowshapeTo *ControlFlowShape) {
	var alreadyCopied bool
	controlflowshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, controlflowshapeFrom)
	if alreadyCopied {
		return
	}
	controlflowshapeFrom.GongCopyBasicFields(controlflowshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if controlflowshapeFrom.ControlFlow != nil {
		controlflowshapeTo.ControlFlow = GongCopyBranchControlFlow(mapOrigCopy, controlflowshapeFrom.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchData(mapOrigCopy map[any]any, dataFrom *Data) (dataTo *Data) {
	var alreadyCopied bool
	dataTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, dataFrom)
	if alreadyCopied {
		return
	}
	dataFrom.GongCopyBasicFields(dataTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range dataFrom.SubDatas {
		dataTo.SubDatas = append(dataTo.SubDatas, GongCopyBranchData(mapOrigCopy, _data))
	}

	return
}

func GongCopyBranchDataFlow(mapOrigCopy map[any]any, dataflowFrom *DataFlow) (dataflowTo *DataFlow) {
	var alreadyCopied bool
	dataflowTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, dataflowFrom)
	if alreadyCopied {
		return
	}
	dataflowFrom.GongCopyBasicFields(dataflowTo)

	//insertion point for the staging of instances referenced by pointers
	if dataflowFrom.StartTask != nil {
		dataflowTo.StartTask = GongCopyBranchTask(mapOrigCopy, dataflowFrom.StartTask)
	}
	if dataflowFrom.EndTask != nil {
		dataflowTo.EndTask = GongCopyBranchTask(mapOrigCopy, dataflowFrom.EndTask)
	}
	if dataflowFrom.StartParticipant != nil {
		dataflowTo.StartParticipant = GongCopyBranchExternalParticipant(mapOrigCopy, dataflowFrom.StartParticipant)
	}
	if dataflowFrom.EndParticipant != nil {
		dataflowTo.EndParticipant = GongCopyBranchExternalParticipant(mapOrigCopy, dataflowFrom.EndParticipant)
	}
	if dataflowFrom.StartDataStore != nil {
		dataflowTo.StartDataStore = GongCopyBranchDataStore(mapOrigCopy, dataflowFrom.StartDataStore)
	}
	if dataflowFrom.EndDataStore != nil {
		dataflowTo.EndDataStore = GongCopyBranchDataStore(mapOrigCopy, dataflowFrom.EndDataStore)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range dataflowFrom.Datas {
		dataflowTo.Datas = append(dataflowTo.Datas, GongCopyBranchData(mapOrigCopy, _data))
	}

	return
}

func GongCopyBranchDataFlowShape(mapOrigCopy map[any]any, dataflowshapeFrom *DataFlowShape) (dataflowshapeTo *DataFlowShape) {
	var alreadyCopied bool
	dataflowshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, dataflowshapeFrom)
	if alreadyCopied {
		return
	}
	dataflowshapeFrom.GongCopyBasicFields(dataflowshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if dataflowshapeFrom.DataFlow != nil {
		dataflowshapeTo.DataFlow = GongCopyBranchDataFlow(mapOrigCopy, dataflowshapeFrom.DataFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDataShape(mapOrigCopy map[any]any, datashapeFrom *DataShape) (datashapeTo *DataShape) {
	var alreadyCopied bool
	datashapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, datashapeFrom)
	if alreadyCopied {
		return
	}
	datashapeFrom.GongCopyBasicFields(datashapeTo)

	//insertion point for the staging of instances referenced by pointers
	if datashapeFrom.Data != nil {
		datashapeTo.Data = GongCopyBranchData(mapOrigCopy, datashapeFrom.Data)
	}
	if datashapeFrom.DataFlow != nil {
		datashapeTo.DataFlow = GongCopyBranchDataFlow(mapOrigCopy, datashapeFrom.DataFlow)
	}
	if datashapeFrom.ControlFlow != nil {
		datashapeTo.ControlFlow = GongCopyBranchControlFlow(mapOrigCopy, datashapeFrom.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDataStore(mapOrigCopy map[any]any, datastoreFrom *DataStore) (datastoreTo *DataStore) {
	var alreadyCopied bool
	datastoreTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, datastoreFrom)
	if alreadyCopied {
		return
	}
	datastoreFrom.GongCopyBasicFields(datastoreTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _datastore := range datastoreFrom.SubDataStores {
		datastoreTo.SubDataStores = append(datastoreTo.SubDataStores, GongCopyBranchDataStore(mapOrigCopy, _datastore))
	}
	for _, _data := range datastoreFrom.Datas {
		datastoreTo.Datas = append(datastoreTo.Datas, GongCopyBranchData(mapOrigCopy, _data))
	}

	return
}

func GongCopyBranchDataStoreShape(mapOrigCopy map[any]any, datastoreshapeFrom *DataStoreShape) (datastoreshapeTo *DataStoreShape) {
	var alreadyCopied bool
	datastoreshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, datastoreshapeFrom)
	if alreadyCopied {
		return
	}
	datastoreshapeFrom.GongCopyBasicFields(datastoreshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if datastoreshapeFrom.DataStore != nil {
		datastoreshapeTo.DataStore = GongCopyBranchDataStore(mapOrigCopy, datastoreshapeFrom.DataStore)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDiagramProcess(mapOrigCopy map[any]any, diagramprocessFrom *DiagramProcess) (diagramprocessTo *DiagramProcess) {
	var alreadyCopied bool
	diagramprocessTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramprocessFrom)
	if alreadyCopied {
		return
	}
	diagramprocessFrom.GongCopyBasicFields(diagramprocessTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _processshape := range diagramprocessFrom.Process_Shapes {
		diagramprocessTo.Process_Shapes = append(diagramprocessTo.Process_Shapes, GongCopyBranchProcessShape(mapOrigCopy, _processshape))
	}
	for _, _process := range diagramprocessFrom.ProcesssWhoseNodeIsExpanded {
		diagramprocessTo.ProcesssWhoseNodeIsExpanded = append(diagramprocessTo.ProcesssWhoseNodeIsExpanded, GongCopyBranchProcess(mapOrigCopy, _process))
	}
	for _, _participantshape := range diagramprocessFrom.Participant_Shapes {
		diagramprocessTo.Participant_Shapes = append(diagramprocessTo.Participant_Shapes, GongCopyBranchParticipantShape(mapOrigCopy, _participantshape))
	}
	for _, _participant := range diagramprocessFrom.ParticipantWhoseNodeIsExpanded {
		diagramprocessTo.ParticipantWhoseNodeIsExpanded = append(diagramprocessTo.ParticipantWhoseNodeIsExpanded, GongCopyBranchParticipant(mapOrigCopy, _participant))
	}
	for _, _externalparticipantshape := range diagramprocessFrom.ExternalParticipant_Shapes {
		diagramprocessTo.ExternalParticipant_Shapes = append(diagramprocessTo.ExternalParticipant_Shapes, GongCopyBranchExternalParticipantShape(mapOrigCopy, _externalparticipantshape))
	}
	for _, _externalparticipant := range diagramprocessFrom.ExternalParticipantWhoseNodeIsExpanded {
		diagramprocessTo.ExternalParticipantWhoseNodeIsExpanded = append(diagramprocessTo.ExternalParticipantWhoseNodeIsExpanded, GongCopyBranchExternalParticipant(mapOrigCopy, _externalparticipant))
	}
	for _, _externalparticipant := range diagramprocessFrom.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
		diagramprocessTo.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded = append(diagramprocessTo.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, GongCopyBranchExternalParticipant(mapOrigCopy, _externalparticipant))
	}
	for _, _externalparticipant := range diagramprocessFrom.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
		diagramprocessTo.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded = append(diagramprocessTo.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, GongCopyBranchExternalParticipant(mapOrigCopy, _externalparticipant))
	}
	for _, _task := range diagramprocessFrom.TasksWhoseNodeIsExpanded {
		diagramprocessTo.TasksWhoseNodeIsExpanded = append(diagramprocessTo.TasksWhoseNodeIsExpanded, GongCopyBranchTask(mapOrigCopy, _task))
	}
	for _, _taskshape := range diagramprocessFrom.Task_Shapes {
		diagramprocessTo.Task_Shapes = append(diagramprocessTo.Task_Shapes, GongCopyBranchTaskShape(mapOrigCopy, _taskshape))
	}
	for _, _controlflow := range diagramprocessFrom.ControlFlowsWhoseNodeIsExpanded {
		diagramprocessTo.ControlFlowsWhoseNodeIsExpanded = append(diagramprocessTo.ControlFlowsWhoseNodeIsExpanded, GongCopyBranchControlFlow(mapOrigCopy, _controlflow))
	}
	for _, _controlflowshape := range diagramprocessFrom.ControlFlow_Shapes {
		diagramprocessTo.ControlFlow_Shapes = append(diagramprocessTo.ControlFlow_Shapes, GongCopyBranchControlFlowShape(mapOrigCopy, _controlflowshape))
	}
	for _, _dataflow := range diagramprocessFrom.DataFlowsWhoseNodeIsExpanded {
		diagramprocessTo.DataFlowsWhoseNodeIsExpanded = append(diagramprocessTo.DataFlowsWhoseNodeIsExpanded, GongCopyBranchDataFlow(mapOrigCopy, _dataflow))
	}
	for _, _dataflowshape := range diagramprocessFrom.DataFlow_Shapes {
		diagramprocessTo.DataFlow_Shapes = append(diagramprocessTo.DataFlow_Shapes, GongCopyBranchDataFlowShape(mapOrigCopy, _dataflowshape))
	}
	for _, _data := range diagramprocessFrom.DatasWhoseNodeIsExpanded {
		diagramprocessTo.DatasWhoseNodeIsExpanded = append(diagramprocessTo.DatasWhoseNodeIsExpanded, GongCopyBranchData(mapOrigCopy, _data))
	}
	for _, _datashape := range diagramprocessFrom.Data_Shapes {
		diagramprocessTo.Data_Shapes = append(diagramprocessTo.Data_Shapes, GongCopyBranchDataShape(mapOrigCopy, _datashape))
	}
	for _, _dataflow := range diagramprocessFrom.DataFlowsWhoseDataNodeIsExpanded {
		diagramprocessTo.DataFlowsWhoseDataNodeIsExpanded = append(diagramprocessTo.DataFlowsWhoseDataNodeIsExpanded, GongCopyBranchDataFlow(mapOrigCopy, _dataflow))
	}
	for _, _controlflow := range diagramprocessFrom.ControlFlowsWhoseDataNodeIsExpanded {
		diagramprocessTo.ControlFlowsWhoseDataNodeIsExpanded = append(diagramprocessTo.ControlFlowsWhoseDataNodeIsExpanded, GongCopyBranchControlFlow(mapOrigCopy, _controlflow))
	}
	for _, _datastoreshape := range diagramprocessFrom.DataStore_Shapes {
		diagramprocessTo.DataStore_Shapes = append(diagramprocessTo.DataStore_Shapes, GongCopyBranchDataStoreShape(mapOrigCopy, _datastoreshape))
	}
	for _, _datastore := range diagramprocessFrom.DataStoresWhoseNodeIsExpanded {
		diagramprocessTo.DataStoresWhoseNodeIsExpanded = append(diagramprocessTo.DataStoresWhoseNodeIsExpanded, GongCopyBranchDataStore(mapOrigCopy, _datastore))
	}
	for _, _datastore := range diagramprocessFrom.DataStoresWhoseOutDataFlowsNodeIsExpanded {
		diagramprocessTo.DataStoresWhoseOutDataFlowsNodeIsExpanded = append(diagramprocessTo.DataStoresWhoseOutDataFlowsNodeIsExpanded, GongCopyBranchDataStore(mapOrigCopy, _datastore))
	}
	for _, _datastore := range diagramprocessFrom.DataStoresWhoseInDataFlowsNodeIsExpanded {
		diagramprocessTo.DataStoresWhoseInDataFlowsNodeIsExpanded = append(diagramprocessTo.DataStoresWhoseInDataFlowsNodeIsExpanded, GongCopyBranchDataStore(mapOrigCopy, _datastore))
	}
	for _, _resource := range diagramprocessFrom.AllocatedResourcesWhoseNodeIsExpanded {
		diagramprocessTo.AllocatedResourcesWhoseNodeIsExpanded = append(diagramprocessTo.AllocatedResourcesWhoseNodeIsExpanded, GongCopyBranchResource(mapOrigCopy, _resource))
	}
	for _, _allocatedresourceshape := range diagramprocessFrom.AllocatedResourceShapes {
		diagramprocessTo.AllocatedResourceShapes = append(diagramprocessTo.AllocatedResourceShapes, GongCopyBranchAllocatedResourceShape(mapOrigCopy, _allocatedresourceshape))
	}
	for _, _process := range diagramprocessFrom.AllocatedProcessesWhoseNodeIsExpanded {
		diagramprocessTo.AllocatedProcessesWhoseNodeIsExpanded = append(diagramprocessTo.AllocatedProcessesWhoseNodeIsExpanded, GongCopyBranchProcess(mapOrigCopy, _process))
	}
	for _, _allocatedprocessshape := range diagramprocessFrom.AllocatedProcessShapes {
		diagramprocessTo.AllocatedProcessShapes = append(diagramprocessTo.AllocatedProcessShapes, GongCopyBranchAllocatedProcessShape(mapOrigCopy, _allocatedprocessshape))
	}
	for _, _noteshape := range diagramprocessFrom.Note_Shapes {
		diagramprocessTo.Note_Shapes = append(diagramprocessTo.Note_Shapes, GongCopyBranchNoteShape(mapOrigCopy, _noteshape))
	}
	for _, _note := range diagramprocessFrom.NotesWhoseNodeIsExpanded {
		diagramprocessTo.NotesWhoseNodeIsExpanded = append(diagramprocessTo.NotesWhoseNodeIsExpanded, GongCopyBranchNote(mapOrigCopy, _note))
	}
	for _, _notetaskshape := range diagramprocessFrom.NoteTaskShapes {
		diagramprocessTo.NoteTaskShapes = append(diagramprocessTo.NoteTaskShapes, GongCopyBranchNoteTaskShape(mapOrigCopy, _notetaskshape))
	}
	for _, _notedataflowshape := range diagramprocessFrom.NoteDataFlowShapes {
		diagramprocessTo.NoteDataFlowShapes = append(diagramprocessTo.NoteDataFlowShapes, GongCopyBranchNoteDataFlowShape(mapOrigCopy, _notedataflowshape))
	}
	for _, _notecontrolflowshape := range diagramprocessFrom.NoteControlFlowShapes {
		diagramprocessTo.NoteControlFlowShapes = append(diagramprocessTo.NoteControlFlowShapes, GongCopyBranchNoteControlFlowShape(mapOrigCopy, _notecontrolflowshape))
	}

	return
}

func GongCopyBranchExternalParticipant(mapOrigCopy map[any]any, externalparticipantFrom *ExternalParticipant) (externalparticipantTo *ExternalParticipant) {
	var alreadyCopied bool
	externalparticipantTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, externalparticipantFrom)
	if alreadyCopied {
		return
	}
	externalparticipantFrom.GongCopyBasicFields(externalparticipantTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range externalparticipantFrom.Resources {
		externalparticipantTo.Resources = append(externalparticipantTo.Resources, GongCopyBranchResource(mapOrigCopy, _resource))
	}
	for _, _process := range externalparticipantFrom.Processes {
		externalparticipantTo.Processes = append(externalparticipantTo.Processes, GongCopyBranchProcess(mapOrigCopy, _process))
	}

	return
}

func GongCopyBranchExternalParticipantShape(mapOrigCopy map[any]any, externalparticipantshapeFrom *ExternalParticipantShape) (externalparticipantshapeTo *ExternalParticipantShape) {
	var alreadyCopied bool
	externalparticipantshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, externalparticipantshapeFrom)
	if alreadyCopied {
		return
	}
	externalparticipantshapeFrom.GongCopyBasicFields(externalparticipantshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if externalparticipantshapeFrom.ExternalParticipant != nil {
		externalparticipantshapeTo.ExternalParticipant = GongCopyBranchExternalParticipant(mapOrigCopy, externalparticipantshapeFrom.ExternalParticipant)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchLibrary(mapOrigCopy map[any]any, libraryFrom *Library) (libraryTo *Library) {
	var alreadyCopied bool
	libraryTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, libraryFrom)
	if alreadyCopied {
		return
	}
	libraryFrom.GongCopyBasicFields(libraryTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range libraryFrom.SubLibraries {
		libraryTo.SubLibraries = append(libraryTo.SubLibraries, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _library := range libraryFrom.SubLibrariesWhoseNodeIsExpanded {
		libraryTo.SubLibrariesWhoseNodeIsExpanded = append(libraryTo.SubLibrariesWhoseNodeIsExpanded, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _process := range libraryFrom.RootProcesses {
		libraryTo.RootProcesses = append(libraryTo.RootProcesses, GongCopyBranchProcess(mapOrigCopy, _process))
	}
	for _, _process := range libraryFrom.ProcesssWhoseNodeIsExpanded {
		libraryTo.ProcesssWhoseNodeIsExpanded = append(libraryTo.ProcesssWhoseNodeIsExpanded, GongCopyBranchProcess(mapOrigCopy, _process))
	}
	for _, _dataflow := range libraryFrom.RootDataFlows {
		libraryTo.RootDataFlows = append(libraryTo.RootDataFlows, GongCopyBranchDataFlow(mapOrigCopy, _dataflow))
	}
	for _, _dataflow := range libraryFrom.DataFlowsWhoseNodeIsExpanded {
		libraryTo.DataFlowsWhoseNodeIsExpanded = append(libraryTo.DataFlowsWhoseNodeIsExpanded, GongCopyBranchDataFlow(mapOrigCopy, _dataflow))
	}
	for _, _controlflow := range libraryFrom.ControlFlowsWhoseNodeIsExpanded {
		libraryTo.ControlFlowsWhoseNodeIsExpanded = append(libraryTo.ControlFlowsWhoseNodeIsExpanded, GongCopyBranchControlFlow(mapOrigCopy, _controlflow))
	}
	for _, _data := range libraryFrom.RootDatas {
		libraryTo.RootDatas = append(libraryTo.RootDatas, GongCopyBranchData(mapOrigCopy, _data))
	}
	for _, _data := range libraryFrom.DatasWhoseNodeIsExpanded {
		libraryTo.DatasWhoseNodeIsExpanded = append(libraryTo.DatasWhoseNodeIsExpanded, GongCopyBranchData(mapOrigCopy, _data))
	}
	for _, _datastore := range libraryFrom.RootDataStores {
		libraryTo.RootDataStores = append(libraryTo.RootDataStores, GongCopyBranchDataStore(mapOrigCopy, _datastore))
	}
	for _, _datastore := range libraryFrom.DataStoresWhoseNodeIsExpanded {
		libraryTo.DataStoresWhoseNodeIsExpanded = append(libraryTo.DataStoresWhoseNodeIsExpanded, GongCopyBranchDataStore(mapOrigCopy, _datastore))
	}
	for _, _resource := range libraryFrom.RootResources {
		libraryTo.RootResources = append(libraryTo.RootResources, GongCopyBranchResource(mapOrigCopy, _resource))
	}
	for _, _resource := range libraryFrom.ResourcesWhoseNodeIsExpanded {
		libraryTo.ResourcesWhoseNodeIsExpanded = append(libraryTo.ResourcesWhoseNodeIsExpanded, GongCopyBranchResource(mapOrigCopy, _resource))
	}
	for _, _participant := range libraryFrom.ParticipantsWhoseNodeIsExpanded {
		libraryTo.ParticipantsWhoseNodeIsExpanded = append(libraryTo.ParticipantsWhoseNodeIsExpanded, GongCopyBranchParticipant(mapOrigCopy, _participant))
	}
	for _, _externalparticipant := range libraryFrom.ExternalParticipantsWhoseNodeIsExpanded {
		libraryTo.ExternalParticipantsWhoseNodeIsExpanded = append(libraryTo.ExternalParticipantsWhoseNodeIsExpanded, GongCopyBranchExternalParticipant(mapOrigCopy, _externalparticipant))
	}
	for _, _note := range libraryFrom.RootNotes {
		libraryTo.RootNotes = append(libraryTo.RootNotes, GongCopyBranchNote(mapOrigCopy, _note))
	}
	for _, _note := range libraryFrom.NotesWhoseNodeIsExpanded {
		libraryTo.NotesWhoseNodeIsExpanded = append(libraryTo.NotesWhoseNodeIsExpanded, GongCopyBranchNote(mapOrigCopy, _note))
	}

	return
}

func GongCopyBranchNote(mapOrigCopy map[any]any, noteFrom *Note) (noteTo *Note) {
	var alreadyCopied bool
	noteTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, noteFrom)
	if alreadyCopied {
		return
	}
	noteFrom.GongCopyBasicFields(noteTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _task := range noteFrom.Tasks {
		noteTo.Tasks = append(noteTo.Tasks, GongCopyBranchTask(mapOrigCopy, _task))
	}
	for _, _dataflow := range noteFrom.DataFlows {
		noteTo.DataFlows = append(noteTo.DataFlows, GongCopyBranchDataFlow(mapOrigCopy, _dataflow))
	}
	for _, _controlflow := range noteFrom.ControlFlows {
		noteTo.ControlFlows = append(noteTo.ControlFlows, GongCopyBranchControlFlow(mapOrigCopy, _controlflow))
	}

	return
}

func GongCopyBranchNoteControlFlowShape(mapOrigCopy map[any]any, notecontrolflowshapeFrom *NoteControlFlowShape) (notecontrolflowshapeTo *NoteControlFlowShape) {
	var alreadyCopied bool
	notecontrolflowshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, notecontrolflowshapeFrom)
	if alreadyCopied {
		return
	}
	notecontrolflowshapeFrom.GongCopyBasicFields(notecontrolflowshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if notecontrolflowshapeFrom.Note != nil {
		notecontrolflowshapeTo.Note = GongCopyBranchNote(mapOrigCopy, notecontrolflowshapeFrom.Note)
	}
	if notecontrolflowshapeFrom.ControlFlow != nil {
		notecontrolflowshapeTo.ControlFlow = GongCopyBranchControlFlow(mapOrigCopy, notecontrolflowshapeFrom.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchNoteDataFlowShape(mapOrigCopy map[any]any, notedataflowshapeFrom *NoteDataFlowShape) (notedataflowshapeTo *NoteDataFlowShape) {
	var alreadyCopied bool
	notedataflowshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, notedataflowshapeFrom)
	if alreadyCopied {
		return
	}
	notedataflowshapeFrom.GongCopyBasicFields(notedataflowshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if notedataflowshapeFrom.Note != nil {
		notedataflowshapeTo.Note = GongCopyBranchNote(mapOrigCopy, notedataflowshapeFrom.Note)
	}
	if notedataflowshapeFrom.DataFlow != nil {
		notedataflowshapeTo.DataFlow = GongCopyBranchDataFlow(mapOrigCopy, notedataflowshapeFrom.DataFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchNoteShape(mapOrigCopy map[any]any, noteshapeFrom *NoteShape) (noteshapeTo *NoteShape) {
	var alreadyCopied bool
	noteshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, noteshapeFrom)
	if alreadyCopied {
		return
	}
	noteshapeFrom.GongCopyBasicFields(noteshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if noteshapeFrom.Note != nil {
		noteshapeTo.Note = GongCopyBranchNote(mapOrigCopy, noteshapeFrom.Note)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchNoteTaskShape(mapOrigCopy map[any]any, notetaskshapeFrom *NoteTaskShape) (notetaskshapeTo *NoteTaskShape) {
	var alreadyCopied bool
	notetaskshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, notetaskshapeFrom)
	if alreadyCopied {
		return
	}
	notetaskshapeFrom.GongCopyBasicFields(notetaskshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if notetaskshapeFrom.Note != nil {
		notetaskshapeTo.Note = GongCopyBranchNote(mapOrigCopy, notetaskshapeFrom.Note)
	}
	if notetaskshapeFrom.Task != nil {
		notetaskshapeTo.Task = GongCopyBranchTask(mapOrigCopy, notetaskshapeFrom.Task)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchParticipant(mapOrigCopy map[any]any, participantFrom *Participant) (participantTo *Participant) {
	var alreadyCopied bool
	participantTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, participantFrom)
	if alreadyCopied {
		return
	}
	participantFrom.GongCopyBasicFields(participantTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range participantFrom.Resources {
		participantTo.Resources = append(participantTo.Resources, GongCopyBranchResource(mapOrigCopy, _resource))
	}
	for _, _task := range participantFrom.Tasks {
		participantTo.Tasks = append(participantTo.Tasks, GongCopyBranchTask(mapOrigCopy, _task))
	}
	for _, _controlflow := range participantFrom.ControlFlows {
		participantTo.ControlFlows = append(participantTo.ControlFlows, GongCopyBranchControlFlow(mapOrigCopy, _controlflow))
	}
	for _, _task := range participantFrom.TaskWhoseOutControlFlowsNodeIsExpanded {
		participantTo.TaskWhoseOutControlFlowsNodeIsExpanded = append(participantTo.TaskWhoseOutControlFlowsNodeIsExpanded, GongCopyBranchTask(mapOrigCopy, _task))
	}
	for _, _task := range participantFrom.TaskWhoseInControlFlowsNodeIsExpanded {
		participantTo.TaskWhoseInControlFlowsNodeIsExpanded = append(participantTo.TaskWhoseInControlFlowsNodeIsExpanded, GongCopyBranchTask(mapOrigCopy, _task))
	}
	for _, _task := range participantFrom.TaskWhoseOutDataFlowsNodeIsExpanded {
		participantTo.TaskWhoseOutDataFlowsNodeIsExpanded = append(participantTo.TaskWhoseOutDataFlowsNodeIsExpanded, GongCopyBranchTask(mapOrigCopy, _task))
	}
	for _, _task := range participantFrom.TaskWhoseInDataFlowsNodeIsExpanded {
		participantTo.TaskWhoseInDataFlowsNodeIsExpanded = append(participantTo.TaskWhoseInDataFlowsNodeIsExpanded, GongCopyBranchTask(mapOrigCopy, _task))
	}

	return
}

func GongCopyBranchParticipantShape(mapOrigCopy map[any]any, participantshapeFrom *ParticipantShape) (participantshapeTo *ParticipantShape) {
	var alreadyCopied bool
	participantshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, participantshapeFrom)
	if alreadyCopied {
		return
	}
	participantshapeFrom.GongCopyBasicFields(participantshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if participantshapeFrom.Participant != nil {
		participantshapeTo.Participant = GongCopyBranchParticipant(mapOrigCopy, participantshapeFrom.Participant)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchProcess(mapOrigCopy map[any]any, processFrom *Process) (processTo *Process) {
	var alreadyCopied bool
	processTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, processFrom)
	if alreadyCopied {
		return
	}
	processFrom.GongCopyBasicFields(processTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _diagramprocess := range processFrom.DiagramProcesss {
		processTo.DiagramProcesss = append(processTo.DiagramProcesss, GongCopyBranchDiagramProcess(mapOrigCopy, _diagramprocess))
	}
	for _, _diagramprocess := range processFrom.DiagramProcessWhoseNodeIsExpanded {
		processTo.DiagramProcessWhoseNodeIsExpanded = append(processTo.DiagramProcessWhoseNodeIsExpanded, GongCopyBranchDiagramProcess(mapOrigCopy, _diagramprocess))
	}
	for _, _process := range processFrom.SubProcesses {
		processTo.SubProcesses = append(processTo.SubProcesses, GongCopyBranchProcess(mapOrigCopy, _process))
	}
	for _, _participant := range processFrom.Participants {
		processTo.Participants = append(processTo.Participants, GongCopyBranchParticipant(mapOrigCopy, _participant))
	}
	for _, _participant := range processFrom.ParticipantWhoseNodeIsExpanded {
		processTo.ParticipantWhoseNodeIsExpanded = append(processTo.ParticipantWhoseNodeIsExpanded, GongCopyBranchParticipant(mapOrigCopy, _participant))
	}
	for _, _dataflow := range processFrom.DataFlows {
		processTo.DataFlows = append(processTo.DataFlows, GongCopyBranchDataFlow(mapOrigCopy, _dataflow))
	}
	for _, _externalparticipant := range processFrom.ExternalParticipants {
		processTo.ExternalParticipants = append(processTo.ExternalParticipants, GongCopyBranchExternalParticipant(mapOrigCopy, _externalparticipant))
	}
	for _, _externalparticipant := range processFrom.ExternalParticipantWhoseNodeIsExpanded {
		processTo.ExternalParticipantWhoseNodeIsExpanded = append(processTo.ExternalParticipantWhoseNodeIsExpanded, GongCopyBranchExternalParticipant(mapOrigCopy, _externalparticipant))
	}

	return
}

func GongCopyBranchProcessShape(mapOrigCopy map[any]any, processshapeFrom *ProcessShape) (processshapeTo *ProcessShape) {
	var alreadyCopied bool
	processshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, processshapeFrom)
	if alreadyCopied {
		return
	}
	processshapeFrom.GongCopyBasicFields(processshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if processshapeFrom.Process != nil {
		processshapeTo.Process = GongCopyBranchProcess(mapOrigCopy, processshapeFrom.Process)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchResource(mapOrigCopy map[any]any, resourceFrom *Resource) (resourceTo *Resource) {
	var alreadyCopied bool
	resourceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, resourceFrom)
	if alreadyCopied {
		return
	}
	resourceFrom.GongCopyBasicFields(resourceTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range resourceFrom.SubResources {
		resourceTo.SubResources = append(resourceTo.SubResources, GongCopyBranchResource(mapOrigCopy, _resource))
	}

	return
}

func GongCopyBranchTask(mapOrigCopy map[any]any, taskFrom *Task) (taskTo *Task) {
	var alreadyCopied bool
	taskTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, taskFrom)
	if alreadyCopied {
		return
	}
	taskFrom.GongCopyBasicFields(taskTo)

	//insertion point for the staging of instances referenced by pointers
	if taskFrom.Type != nil {
		taskTo.Type = GongCopyBranchProcess(mapOrigCopy, taskFrom.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchTaskShape(mapOrigCopy map[any]any, taskshapeFrom *TaskShape) (taskshapeTo *TaskShape) {
	var alreadyCopied bool
	taskshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, taskshapeFrom)
	if alreadyCopied {
		return
	}
	taskshapeFrom.GongCopyBasicFields(taskshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if taskshapeFrom.Task != nil {
		taskshapeTo.Task = GongCopyBranchTask(mapOrigCopy, taskshapeFrom.Task)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

// UnstageBranch stages instance and apply UnstageBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the insance
//
// the algorithm stops along the course of graph if a vertex is already staged
// UnstageBranch is the Stage method that unstages instance and applies UnstageBranch recursively.
func (stage *Stage) UnstageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongUnstageBranch(stage)
	}
}

// insertion point for unstage branch per struct
func (allocatedprocessshape *AllocatedProcessShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(allocatedprocessshape) {
		return
	}

	allocatedprocessshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if allocatedprocessshape.ExternalParticipant != nil {
		stage.UnstageBranch(allocatedprocessshape.ExternalParticipant)
	}
	if allocatedprocessshape.Process != nil {
		stage.UnstageBranch(allocatedprocessshape.Process)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (allocatedresourceshape *AllocatedResourceShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(allocatedresourceshape) {
		return
	}

	allocatedresourceshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if allocatedresourceshape.Participant != nil {
		stage.UnstageBranch(allocatedresourceshape.Participant)
	}
	if allocatedresourceshape.ExternalParticipant != nil {
		stage.UnstageBranch(allocatedresourceshape.ExternalParticipant)
	}
	if allocatedresourceshape.Resource != nil {
		stage.UnstageBranch(allocatedresourceshape.Resource)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (controlflow *ControlFlow) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(controlflow) {
		return
	}

	controlflow.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if controlflow.Start != nil {
		stage.UnstageBranch(controlflow.Start)
	}
	if controlflow.End != nil {
		stage.UnstageBranch(controlflow.End)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range controlflow.Datas {
		stage.UnstageBranch(_data)
	}

}

func (controlflowshape *ControlFlowShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(controlflowshape) {
		return
	}

	controlflowshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if controlflowshape.ControlFlow != nil {
		stage.UnstageBranch(controlflowshape.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (data *Data) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(data) {
		return
	}

	data.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range data.SubDatas {
		stage.UnstageBranch(_data)
	}

}

func (dataflow *DataFlow) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(dataflow) {
		return
	}

	dataflow.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if dataflow.StartTask != nil {
		stage.UnstageBranch(dataflow.StartTask)
	}
	if dataflow.EndTask != nil {
		stage.UnstageBranch(dataflow.EndTask)
	}
	if dataflow.StartParticipant != nil {
		stage.UnstageBranch(dataflow.StartParticipant)
	}
	if dataflow.EndParticipant != nil {
		stage.UnstageBranch(dataflow.EndParticipant)
	}
	if dataflow.StartDataStore != nil {
		stage.UnstageBranch(dataflow.StartDataStore)
	}
	if dataflow.EndDataStore != nil {
		stage.UnstageBranch(dataflow.EndDataStore)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _data := range dataflow.Datas {
		stage.UnstageBranch(_data)
	}

}

func (dataflowshape *DataFlowShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(dataflowshape) {
		return
	}

	dataflowshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if dataflowshape.DataFlow != nil {
		stage.UnstageBranch(dataflowshape.DataFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (datashape *DataShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(datashape) {
		return
	}

	datashape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if datashape.Data != nil {
		stage.UnstageBranch(datashape.Data)
	}
	if datashape.DataFlow != nil {
		stage.UnstageBranch(datashape.DataFlow)
	}
	if datashape.ControlFlow != nil {
		stage.UnstageBranch(datashape.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (datastore *DataStore) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(datastore) {
		return
	}

	datastore.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _datastore := range datastore.SubDataStores {
		stage.UnstageBranch(_datastore)
	}
	for _, _data := range datastore.Datas {
		stage.UnstageBranch(_data)
	}

}

func (datastoreshape *DataStoreShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(datastoreshape) {
		return
	}

	datastoreshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if datastoreshape.DataStore != nil {
		stage.UnstageBranch(datastoreshape.DataStore)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagramprocess *DiagramProcess) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramprocess) {
		return
	}

	diagramprocess.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _processshape := range diagramprocess.Process_Shapes {
		stage.UnstageBranch(_processshape)
	}
	for _, _process := range diagramprocess.ProcesssWhoseNodeIsExpanded {
		stage.UnstageBranch(_process)
	}
	for _, _participantshape := range diagramprocess.Participant_Shapes {
		stage.UnstageBranch(_participantshape)
	}
	for _, _participant := range diagramprocess.ParticipantWhoseNodeIsExpanded {
		stage.UnstageBranch(_participant)
	}
	for _, _externalparticipantshape := range diagramprocess.ExternalParticipant_Shapes {
		stage.UnstageBranch(_externalparticipantshape)
	}
	for _, _externalparticipant := range diagramprocess.ExternalParticipantWhoseNodeIsExpanded {
		stage.UnstageBranch(_externalparticipant)
	}
	for _, _externalparticipant := range diagramprocess.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
		stage.UnstageBranch(_externalparticipant)
	}
	for _, _externalparticipant := range diagramprocess.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
		stage.UnstageBranch(_externalparticipant)
	}
	for _, _task := range diagramprocess.TasksWhoseNodeIsExpanded {
		stage.UnstageBranch(_task)
	}
	for _, _taskshape := range diagramprocess.Task_Shapes {
		stage.UnstageBranch(_taskshape)
	}
	for _, _controlflow := range diagramprocess.ControlFlowsWhoseNodeIsExpanded {
		stage.UnstageBranch(_controlflow)
	}
	for _, _controlflowshape := range diagramprocess.ControlFlow_Shapes {
		stage.UnstageBranch(_controlflowshape)
	}
	for _, _dataflow := range diagramprocess.DataFlowsWhoseNodeIsExpanded {
		stage.UnstageBranch(_dataflow)
	}
	for _, _dataflowshape := range diagramprocess.DataFlow_Shapes {
		stage.UnstageBranch(_dataflowshape)
	}
	for _, _data := range diagramprocess.DatasWhoseNodeIsExpanded {
		stage.UnstageBranch(_data)
	}
	for _, _datashape := range diagramprocess.Data_Shapes {
		stage.UnstageBranch(_datashape)
	}
	for _, _dataflow := range diagramprocess.DataFlowsWhoseDataNodeIsExpanded {
		stage.UnstageBranch(_dataflow)
	}
	for _, _controlflow := range diagramprocess.ControlFlowsWhoseDataNodeIsExpanded {
		stage.UnstageBranch(_controlflow)
	}
	for _, _datastoreshape := range diagramprocess.DataStore_Shapes {
		stage.UnstageBranch(_datastoreshape)
	}
	for _, _datastore := range diagramprocess.DataStoresWhoseNodeIsExpanded {
		stage.UnstageBranch(_datastore)
	}
	for _, _datastore := range diagramprocess.DataStoresWhoseOutDataFlowsNodeIsExpanded {
		stage.UnstageBranch(_datastore)
	}
	for _, _datastore := range diagramprocess.DataStoresWhoseInDataFlowsNodeIsExpanded {
		stage.UnstageBranch(_datastore)
	}
	for _, _resource := range diagramprocess.AllocatedResourcesWhoseNodeIsExpanded {
		stage.UnstageBranch(_resource)
	}
	for _, _allocatedresourceshape := range diagramprocess.AllocatedResourceShapes {
		stage.UnstageBranch(_allocatedresourceshape)
	}
	for _, _process := range diagramprocess.AllocatedProcessesWhoseNodeIsExpanded {
		stage.UnstageBranch(_process)
	}
	for _, _allocatedprocessshape := range diagramprocess.AllocatedProcessShapes {
		stage.UnstageBranch(_allocatedprocessshape)
	}
	for _, _noteshape := range diagramprocess.Note_Shapes {
		stage.UnstageBranch(_noteshape)
	}
	for _, _note := range diagramprocess.NotesWhoseNodeIsExpanded {
		stage.UnstageBranch(_note)
	}
	for _, _notetaskshape := range diagramprocess.NoteTaskShapes {
		stage.UnstageBranch(_notetaskshape)
	}
	for _, _notedataflowshape := range diagramprocess.NoteDataFlowShapes {
		stage.UnstageBranch(_notedataflowshape)
	}
	for _, _notecontrolflowshape := range diagramprocess.NoteControlFlowShapes {
		stage.UnstageBranch(_notecontrolflowshape)
	}

}

func (externalparticipant *ExternalParticipant) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(externalparticipant) {
		return
	}

	externalparticipant.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range externalparticipant.Resources {
		stage.UnstageBranch(_resource)
	}
	for _, _process := range externalparticipant.Processes {
		stage.UnstageBranch(_process)
	}

}

func (externalparticipantshape *ExternalParticipantShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(externalparticipantshape) {
		return
	}

	externalparticipantshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if externalparticipantshape.ExternalParticipant != nil {
		stage.UnstageBranch(externalparticipantshape.ExternalParticipant)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (library *Library) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(library) {
		return
	}

	library.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.UnstageBranch(_library)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.UnstageBranch(_library)
	}
	for _, _process := range library.RootProcesses {
		stage.UnstageBranch(_process)
	}
	for _, _process := range library.ProcesssWhoseNodeIsExpanded {
		stage.UnstageBranch(_process)
	}
	for _, _dataflow := range library.RootDataFlows {
		stage.UnstageBranch(_dataflow)
	}
	for _, _dataflow := range library.DataFlowsWhoseNodeIsExpanded {
		stage.UnstageBranch(_dataflow)
	}
	for _, _controlflow := range library.ControlFlowsWhoseNodeIsExpanded {
		stage.UnstageBranch(_controlflow)
	}
	for _, _data := range library.RootDatas {
		stage.UnstageBranch(_data)
	}
	for _, _data := range library.DatasWhoseNodeIsExpanded {
		stage.UnstageBranch(_data)
	}
	for _, _datastore := range library.RootDataStores {
		stage.UnstageBranch(_datastore)
	}
	for _, _datastore := range library.DataStoresWhoseNodeIsExpanded {
		stage.UnstageBranch(_datastore)
	}
	for _, _resource := range library.RootResources {
		stage.UnstageBranch(_resource)
	}
	for _, _resource := range library.ResourcesWhoseNodeIsExpanded {
		stage.UnstageBranch(_resource)
	}
	for _, _participant := range library.ParticipantsWhoseNodeIsExpanded {
		stage.UnstageBranch(_participant)
	}
	for _, _externalparticipant := range library.ExternalParticipantsWhoseNodeIsExpanded {
		stage.UnstageBranch(_externalparticipant)
	}
	for _, _note := range library.RootNotes {
		stage.UnstageBranch(_note)
	}
	for _, _note := range library.NotesWhoseNodeIsExpanded {
		stage.UnstageBranch(_note)
	}

}

func (note *Note) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(note) {
		return
	}

	note.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _task := range note.Tasks {
		stage.UnstageBranch(_task)
	}
	for _, _dataflow := range note.DataFlows {
		stage.UnstageBranch(_dataflow)
	}
	for _, _controlflow := range note.ControlFlows {
		stage.UnstageBranch(_controlflow)
	}

}

func (notecontrolflowshape *NoteControlFlowShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(notecontrolflowshape) {
		return
	}

	notecontrolflowshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if notecontrolflowshape.Note != nil {
		stage.UnstageBranch(notecontrolflowshape.Note)
	}
	if notecontrolflowshape.ControlFlow != nil {
		stage.UnstageBranch(notecontrolflowshape.ControlFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (notedataflowshape *NoteDataFlowShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(notedataflowshape) {
		return
	}

	notedataflowshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if notedataflowshape.Note != nil {
		stage.UnstageBranch(notedataflowshape.Note)
	}
	if notedataflowshape.DataFlow != nil {
		stage.UnstageBranch(notedataflowshape.DataFlow)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (noteshape *NoteShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(noteshape) {
		return
	}

	noteshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if noteshape.Note != nil {
		stage.UnstageBranch(noteshape.Note)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (notetaskshape *NoteTaskShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(notetaskshape) {
		return
	}

	notetaskshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if notetaskshape.Note != nil {
		stage.UnstageBranch(notetaskshape.Note)
	}
	if notetaskshape.Task != nil {
		stage.UnstageBranch(notetaskshape.Task)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (participant *Participant) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(participant) {
		return
	}

	participant.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range participant.Resources {
		stage.UnstageBranch(_resource)
	}
	for _, _task := range participant.Tasks {
		stage.UnstageBranch(_task)
	}
	for _, _controlflow := range participant.ControlFlows {
		stage.UnstageBranch(_controlflow)
	}
	for _, _task := range participant.TaskWhoseOutControlFlowsNodeIsExpanded {
		stage.UnstageBranch(_task)
	}
	for _, _task := range participant.TaskWhoseInControlFlowsNodeIsExpanded {
		stage.UnstageBranch(_task)
	}
	for _, _task := range participant.TaskWhoseOutDataFlowsNodeIsExpanded {
		stage.UnstageBranch(_task)
	}
	for _, _task := range participant.TaskWhoseInDataFlowsNodeIsExpanded {
		stage.UnstageBranch(_task)
	}

}

func (participantshape *ParticipantShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(participantshape) {
		return
	}

	participantshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if participantshape.Participant != nil {
		stage.UnstageBranch(participantshape.Participant)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (process *Process) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(process) {
		return
	}

	process.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _diagramprocess := range process.DiagramProcesss {
		stage.UnstageBranch(_diagramprocess)
	}
	for _, _diagramprocess := range process.DiagramProcessWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagramprocess)
	}
	for _, _process := range process.SubProcesses {
		stage.UnstageBranch(_process)
	}
	for _, _participant := range process.Participants {
		stage.UnstageBranch(_participant)
	}
	for _, _participant := range process.ParticipantWhoseNodeIsExpanded {
		stage.UnstageBranch(_participant)
	}
	for _, _dataflow := range process.DataFlows {
		stage.UnstageBranch(_dataflow)
	}
	for _, _externalparticipant := range process.ExternalParticipants {
		stage.UnstageBranch(_externalparticipant)
	}
	for _, _externalparticipant := range process.ExternalParticipantWhoseNodeIsExpanded {
		stage.UnstageBranch(_externalparticipant)
	}

}

func (processshape *ProcessShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(processshape) {
		return
	}

	processshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if processshape.Process != nil {
		stage.UnstageBranch(processshape.Process)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (resource *Resource) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(resource) {
		return
	}

	resource.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resource := range resource.SubResources {
		stage.UnstageBranch(_resource)
	}

}

func (task *Task) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(task) {
		return
	}

	task.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if task.Type != nil {
		stage.UnstageBranch(task.Type)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (taskshape *TaskShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(taskshape) {
		return
	}

	taskshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if taskshape.Task != nil {
		stage.UnstageBranch(taskshape.Task)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// insertion point for pointer reconstruction from references
func (reference *AllocatedProcessShape) GongReconstructPointersFromReferences(stage *Stage, instance *AllocatedProcessShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ExternalParticipant, stage.ExternalParticipants_reference, instance.ExternalParticipant)
	__gong__reconstructPointer(&reference.Process, stage.Processs_reference, instance.Process)
	// insertion point for slice of pointers field
}

func (reference *AllocatedResourceShape) GongReconstructPointersFromReferences(stage *Stage, instance *AllocatedResourceShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Participant, stage.Participants_reference, instance.Participant)
	__gong__reconstructPointer(&reference.ExternalParticipant, stage.ExternalParticipants_reference, instance.ExternalParticipant)
	__gong__reconstructPointer(&reference.Resource, stage.Resources_reference, instance.Resource)
	// insertion point for slice of pointers field
}

func (reference *ControlFlow) GongReconstructPointersFromReferences(stage *Stage, instance *ControlFlow) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Start, stage.Tasks_reference, instance.Start)
	__gong__reconstructPointer(&reference.End, stage.Tasks_reference, instance.End)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Datas, stage.Datas_reference, instance.Datas)
}

func (reference *ControlFlowShape) GongReconstructPointersFromReferences(stage *Stage, instance *ControlFlowShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ControlFlow, stage.ControlFlows_reference, instance.ControlFlow)
	// insertion point for slice of pointers field
}

func (reference *Data) GongReconstructPointersFromReferences(stage *Stage, instance *Data) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubDatas, stage.Datas_reference, instance.SubDatas)
}

func (reference *DataFlow) GongReconstructPointersFromReferences(stage *Stage, instance *DataFlow) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.StartTask, stage.Tasks_reference, instance.StartTask)
	__gong__reconstructPointer(&reference.EndTask, stage.Tasks_reference, instance.EndTask)
	__gong__reconstructPointer(&reference.StartParticipant, stage.ExternalParticipants_reference, instance.StartParticipant)
	__gong__reconstructPointer(&reference.EndParticipant, stage.ExternalParticipants_reference, instance.EndParticipant)
	__gong__reconstructPointer(&reference.StartDataStore, stage.DataStores_reference, instance.StartDataStore)
	__gong__reconstructPointer(&reference.EndDataStore, stage.DataStores_reference, instance.EndDataStore)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Datas, stage.Datas_reference, instance.Datas)
}

func (reference *DataFlowShape) GongReconstructPointersFromReferences(stage *Stage, instance *DataFlowShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.DataFlow, stage.DataFlows_reference, instance.DataFlow)
	// insertion point for slice of pointers field
}

func (reference *DataShape) GongReconstructPointersFromReferences(stage *Stage, instance *DataShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Data, stage.Datas_reference, instance.Data)
	__gong__reconstructPointer(&reference.DataFlow, stage.DataFlows_reference, instance.DataFlow)
	__gong__reconstructPointer(&reference.ControlFlow, stage.ControlFlows_reference, instance.ControlFlow)
	// insertion point for slice of pointers field
}

func (reference *DataStore) GongReconstructPointersFromReferences(stage *Stage, instance *DataStore) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubDataStores, stage.DataStores_reference, instance.SubDataStores)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Datas, stage.Datas_reference, instance.Datas)
}

func (reference *DataStoreShape) GongReconstructPointersFromReferences(stage *Stage, instance *DataStoreShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.DataStore, stage.DataStores_reference, instance.DataStore)
	// insertion point for slice of pointers field
}

func (reference *DiagramProcess) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramProcess) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Process_Shapes, stage.ProcessShapes_reference, instance.Process_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ProcesssWhoseNodeIsExpanded, stage.Processs_reference, instance.ProcesssWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Participant_Shapes, stage.ParticipantShapes_reference, instance.Participant_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ParticipantWhoseNodeIsExpanded, stage.Participants_reference, instance.ParticipantWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipant_Shapes, stage.ExternalParticipantShapes_reference, instance.ExternalParticipant_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipantWhoseNodeIsExpanded, stage.ExternalParticipants_reference, instance.ExternalParticipantWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, stage.ExternalParticipants_reference, instance.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, stage.ExternalParticipants_reference, instance.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.TasksWhoseNodeIsExpanded, stage.Tasks_reference, instance.TasksWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Task_Shapes, stage.TaskShapes_reference, instance.Task_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlFlowsWhoseNodeIsExpanded, stage.ControlFlows_reference, instance.ControlFlowsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlFlow_Shapes, stage.ControlFlowShapes_reference, instance.ControlFlow_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataFlowsWhoseNodeIsExpanded, stage.DataFlows_reference, instance.DataFlowsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataFlow_Shapes, stage.DataFlowShapes_reference, instance.DataFlow_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DatasWhoseNodeIsExpanded, stage.Datas_reference, instance.DatasWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Data_Shapes, stage.DataShapes_reference, instance.Data_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataFlowsWhoseDataNodeIsExpanded, stage.DataFlows_reference, instance.DataFlowsWhoseDataNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlFlowsWhoseDataNodeIsExpanded, stage.ControlFlows_reference, instance.ControlFlowsWhoseDataNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataStore_Shapes, stage.DataStoreShapes_reference, instance.DataStore_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataStoresWhoseNodeIsExpanded, stage.DataStores_reference, instance.DataStoresWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataStoresWhoseOutDataFlowsNodeIsExpanded, stage.DataStores_reference, instance.DataStoresWhoseOutDataFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataStoresWhoseInDataFlowsNodeIsExpanded, stage.DataStores_reference, instance.DataStoresWhoseInDataFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AllocatedResourcesWhoseNodeIsExpanded, stage.Resources_reference, instance.AllocatedResourcesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AllocatedResourceShapes, stage.AllocatedResourceShapes_reference, instance.AllocatedResourceShapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AllocatedProcessesWhoseNodeIsExpanded, stage.Processs_reference, instance.AllocatedProcessesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.AllocatedProcessShapes, stage.AllocatedProcessShapes_reference, instance.AllocatedProcessShapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Note_Shapes, stage.NoteShapes_reference, instance.Note_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.NotesWhoseNodeIsExpanded, stage.Notes_reference, instance.NotesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.NoteTaskShapes, stage.NoteTaskShapes_reference, instance.NoteTaskShapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.NoteDataFlowShapes, stage.NoteDataFlowShapes_reference, instance.NoteDataFlowShapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.NoteControlFlowShapes, stage.NoteControlFlowShapes_reference, instance.NoteControlFlowShapes)
}

func (reference *ExternalParticipant) GongReconstructPointersFromReferences(stage *Stage, instance *ExternalParticipant) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Resources, stage.Resources_reference, instance.Resources)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Processes, stage.Processs_reference, instance.Processes)
}

func (reference *ExternalParticipantShape) GongReconstructPointersFromReferences(stage *Stage, instance *ExternalParticipantShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ExternalParticipant, stage.ExternalParticipants_reference, instance.ExternalParticipant)
	// insertion point for slice of pointers field
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RootProcesses, stage.Processs_reference, instance.RootProcesses)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ProcesssWhoseNodeIsExpanded, stage.Processs_reference, instance.ProcesssWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RootDataFlows, stage.DataFlows_reference, instance.RootDataFlows)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataFlowsWhoseNodeIsExpanded, stage.DataFlows_reference, instance.DataFlowsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlFlowsWhoseNodeIsExpanded, stage.ControlFlows_reference, instance.ControlFlowsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RootDatas, stage.Datas_reference, instance.RootDatas)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DatasWhoseNodeIsExpanded, stage.Datas_reference, instance.DatasWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RootDataStores, stage.DataStores_reference, instance.RootDataStores)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataStoresWhoseNodeIsExpanded, stage.DataStores_reference, instance.DataStoresWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RootResources, stage.Resources_reference, instance.RootResources)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourcesWhoseNodeIsExpanded, stage.Resources_reference, instance.ResourcesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ParticipantsWhoseNodeIsExpanded, stage.Participants_reference, instance.ParticipantsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipantsWhoseNodeIsExpanded, stage.ExternalParticipants_reference, instance.ExternalParticipantsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RootNotes, stage.Notes_reference, instance.RootNotes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.NotesWhoseNodeIsExpanded, stage.Notes_reference, instance.NotesWhoseNodeIsExpanded)
}

func (reference *Note) GongReconstructPointersFromReferences(stage *Stage, instance *Note) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Tasks, stage.Tasks_reference, instance.Tasks)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataFlows, stage.DataFlows_reference, instance.DataFlows)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlFlows, stage.ControlFlows_reference, instance.ControlFlows)
}

func (reference *NoteControlFlowShape) GongReconstructPointersFromReferences(stage *Stage, instance *NoteControlFlowShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Note, stage.Notes_reference, instance.Note)
	__gong__reconstructPointer(&reference.ControlFlow, stage.ControlFlows_reference, instance.ControlFlow)
	// insertion point for slice of pointers field
}

func (reference *NoteDataFlowShape) GongReconstructPointersFromReferences(stage *Stage, instance *NoteDataFlowShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Note, stage.Notes_reference, instance.Note)
	__gong__reconstructPointer(&reference.DataFlow, stage.DataFlows_reference, instance.DataFlow)
	// insertion point for slice of pointers field
}

func (reference *NoteShape) GongReconstructPointersFromReferences(stage *Stage, instance *NoteShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Note, stage.Notes_reference, instance.Note)
	// insertion point for slice of pointers field
}

func (reference *NoteTaskShape) GongReconstructPointersFromReferences(stage *Stage, instance *NoteTaskShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Note, stage.Notes_reference, instance.Note)
	__gong__reconstructPointer(&reference.Task, stage.Tasks_reference, instance.Task)
	// insertion point for slice of pointers field
}

func (reference *Participant) GongReconstructPointersFromReferences(stage *Stage, instance *Participant) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Resources, stage.Resources_reference, instance.Resources)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Tasks, stage.Tasks_reference, instance.Tasks)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlFlows, stage.ControlFlows_reference, instance.ControlFlows)
	__gong__reconstructSliceOfPointersFromReferences(&reference.TaskWhoseOutControlFlowsNodeIsExpanded, stage.Tasks_reference, instance.TaskWhoseOutControlFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.TaskWhoseInControlFlowsNodeIsExpanded, stage.Tasks_reference, instance.TaskWhoseInControlFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.TaskWhoseOutDataFlowsNodeIsExpanded, stage.Tasks_reference, instance.TaskWhoseOutDataFlowsNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.TaskWhoseInDataFlowsNodeIsExpanded, stage.Tasks_reference, instance.TaskWhoseInDataFlowsNodeIsExpanded)
}

func (reference *ParticipantShape) GongReconstructPointersFromReferences(stage *Stage, instance *ParticipantShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Participant, stage.Participants_reference, instance.Participant)
	// insertion point for slice of pointers field
}

func (reference *Process) GongReconstructPointersFromReferences(stage *Stage, instance *Process) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramProcesss, stage.DiagramProcesss_reference, instance.DiagramProcesss)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramProcessWhoseNodeIsExpanded, stage.DiagramProcesss_reference, instance.DiagramProcessWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubProcesses, stage.Processs_reference, instance.SubProcesses)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Participants, stage.Participants_reference, instance.Participants)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ParticipantWhoseNodeIsExpanded, stage.Participants_reference, instance.ParticipantWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataFlows, stage.DataFlows_reference, instance.DataFlows)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipants, stage.ExternalParticipants_reference, instance.ExternalParticipants)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ExternalParticipantWhoseNodeIsExpanded, stage.ExternalParticipants_reference, instance.ExternalParticipantWhoseNodeIsExpanded)
}

func (reference *ProcessShape) GongReconstructPointersFromReferences(stage *Stage, instance *ProcessShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Process, stage.Processs_reference, instance.Process)
	// insertion point for slice of pointers field
}

func (reference *Resource) GongReconstructPointersFromReferences(stage *Stage, instance *Resource) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubResources, stage.Resources_reference, instance.SubResources)
}

func (reference *Task) GongReconstructPointersFromReferences(stage *Stage, instance *Task) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Type, stage.Processs_reference, instance.Type)
	// insertion point for slice of pointers field
}

func (reference *TaskShape) GongReconstructPointersFromReferences(stage *Stage, instance *TaskShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Task, stage.Tasks_reference, instance.Task)
	// insertion point for slice of pointers field
}

// insertion point for pointer reconstruction from instances
func (reference *AllocatedProcessShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ExternalParticipant, stage.ExternalParticipants_instance)
	__gong__reconstructPointerFromInstance(&reference.Process, stage.Processs_instance)
	// insertion point for slice of pointers fields
}

func (reference *AllocatedResourceShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Participant, stage.Participants_instance)
	__gong__reconstructPointerFromInstance(&reference.ExternalParticipant, stage.ExternalParticipants_instance)
	__gong__reconstructPointerFromInstance(&reference.Resource, stage.Resources_instance)
	// insertion point for slice of pointers fields
}

func (reference *ControlFlow) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Start, stage.Tasks_instance)
	__gong__reconstructPointerFromInstance(&reference.End, stage.Tasks_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Datas, stage.Datas_instance)
}

func (reference *ControlFlowShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ControlFlow, stage.ControlFlows_instance)
	// insertion point for slice of pointers fields
}

func (reference *Data) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubDatas, stage.Datas_instance)
}

func (reference *DataFlow) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.StartTask, stage.Tasks_instance)
	__gong__reconstructPointerFromInstance(&reference.EndTask, stage.Tasks_instance)
	__gong__reconstructPointerFromInstance(&reference.StartParticipant, stage.ExternalParticipants_instance)
	__gong__reconstructPointerFromInstance(&reference.EndParticipant, stage.ExternalParticipants_instance)
	__gong__reconstructPointerFromInstance(&reference.StartDataStore, stage.DataStores_instance)
	__gong__reconstructPointerFromInstance(&reference.EndDataStore, stage.DataStores_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Datas, stage.Datas_instance)
}

func (reference *DataFlowShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.DataFlow, stage.DataFlows_instance)
	// insertion point for slice of pointers fields
}

func (reference *DataShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Data, stage.Datas_instance)
	__gong__reconstructPointerFromInstance(&reference.DataFlow, stage.DataFlows_instance)
	__gong__reconstructPointerFromInstance(&reference.ControlFlow, stage.ControlFlows_instance)
	// insertion point for slice of pointers fields
}

func (reference *DataStore) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubDataStores, stage.DataStores_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Datas, stage.Datas_instance)
}

func (reference *DataStoreShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.DataStore, stage.DataStores_instance)
	// insertion point for slice of pointers fields
}

func (reference *DiagramProcess) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Process_Shapes, stage.ProcessShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ProcesssWhoseNodeIsExpanded, stage.Processs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Participant_Shapes, stage.ParticipantShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ParticipantWhoseNodeIsExpanded, stage.Participants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipant_Shapes, stage.ExternalParticipantShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipantWhoseNodeIsExpanded, stage.ExternalParticipants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, stage.ExternalParticipants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, stage.ExternalParticipants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.TasksWhoseNodeIsExpanded, stage.Tasks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Task_Shapes, stage.TaskShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlFlowsWhoseNodeIsExpanded, stage.ControlFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlFlow_Shapes, stage.ControlFlowShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataFlowsWhoseNodeIsExpanded, stage.DataFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataFlow_Shapes, stage.DataFlowShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DatasWhoseNodeIsExpanded, stage.Datas_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Data_Shapes, stage.DataShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataFlowsWhoseDataNodeIsExpanded, stage.DataFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlFlowsWhoseDataNodeIsExpanded, stage.ControlFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataStore_Shapes, stage.DataStoreShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataStoresWhoseNodeIsExpanded, stage.DataStores_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataStoresWhoseOutDataFlowsNodeIsExpanded, stage.DataStores_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataStoresWhoseInDataFlowsNodeIsExpanded, stage.DataStores_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AllocatedResourcesWhoseNodeIsExpanded, stage.Resources_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AllocatedResourceShapes, stage.AllocatedResourceShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AllocatedProcessesWhoseNodeIsExpanded, stage.Processs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.AllocatedProcessShapes, stage.AllocatedProcessShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Note_Shapes, stage.NoteShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.NotesWhoseNodeIsExpanded, stage.Notes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.NoteTaskShapes, stage.NoteTaskShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.NoteDataFlowShapes, stage.NoteDataFlowShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.NoteControlFlowShapes, stage.NoteControlFlowShapes_instance)
}

func (reference *ExternalParticipant) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Resources, stage.Resources_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Processes, stage.Processs_instance)
}

func (reference *ExternalParticipantShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ExternalParticipant, stage.ExternalParticipants_instance)
	// insertion point for slice of pointers fields
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RootProcesses, stage.Processs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ProcesssWhoseNodeIsExpanded, stage.Processs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RootDataFlows, stage.DataFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataFlowsWhoseNodeIsExpanded, stage.DataFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlFlowsWhoseNodeIsExpanded, stage.ControlFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RootDatas, stage.Datas_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DatasWhoseNodeIsExpanded, stage.Datas_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RootDataStores, stage.DataStores_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataStoresWhoseNodeIsExpanded, stage.DataStores_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RootResources, stage.Resources_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourcesWhoseNodeIsExpanded, stage.Resources_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ParticipantsWhoseNodeIsExpanded, stage.Participants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipantsWhoseNodeIsExpanded, stage.ExternalParticipants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RootNotes, stage.Notes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.NotesWhoseNodeIsExpanded, stage.Notes_instance)
}

func (reference *Note) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Tasks, stage.Tasks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataFlows, stage.DataFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlFlows, stage.ControlFlows_instance)
}

func (reference *NoteControlFlowShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Note, stage.Notes_instance)
	__gong__reconstructPointerFromInstance(&reference.ControlFlow, stage.ControlFlows_instance)
	// insertion point for slice of pointers fields
}

func (reference *NoteDataFlowShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Note, stage.Notes_instance)
	__gong__reconstructPointerFromInstance(&reference.DataFlow, stage.DataFlows_instance)
	// insertion point for slice of pointers fields
}

func (reference *NoteShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Note, stage.Notes_instance)
	// insertion point for slice of pointers fields
}

func (reference *NoteTaskShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Note, stage.Notes_instance)
	__gong__reconstructPointerFromInstance(&reference.Task, stage.Tasks_instance)
	// insertion point for slice of pointers fields
}

func (reference *Participant) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Resources, stage.Resources_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Tasks, stage.Tasks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlFlows, stage.ControlFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.TaskWhoseOutControlFlowsNodeIsExpanded, stage.Tasks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.TaskWhoseInControlFlowsNodeIsExpanded, stage.Tasks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.TaskWhoseOutDataFlowsNodeIsExpanded, stage.Tasks_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.TaskWhoseInDataFlowsNodeIsExpanded, stage.Tasks_instance)
}

func (reference *ParticipantShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Participant, stage.Participants_instance)
	// insertion point for slice of pointers fields
}

func (reference *Process) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramProcesss, stage.DiagramProcesss_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramProcessWhoseNodeIsExpanded, stage.DiagramProcesss_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubProcesses, stage.Processs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Participants, stage.Participants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ParticipantWhoseNodeIsExpanded, stage.Participants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataFlows, stage.DataFlows_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipants, stage.ExternalParticipants_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ExternalParticipantWhoseNodeIsExpanded, stage.ExternalParticipants_instance)
}

func (reference *ProcessShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Process, stage.Processs_instance)
	// insertion point for slice of pointers fields
}

func (reference *Resource) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubResources, stage.Resources_instance)
}

func (reference *Task) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Type, stage.Processs_instance)
	// insertion point for slice of pointers fields
}

func (reference *TaskShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Task, stage.Tasks_instance)
	// insertion point for slice of pointers fields
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (allocatedprocessshape *AllocatedProcessShape) GongDiff(stage *Stage, allocatedprocessshapeOther *AllocatedProcessShape) (diffs []string) {
	// insertion point for field diffs
	if allocatedprocessshape.Name != allocatedprocessshapeOther.Name {
		diffs = append(diffs, allocatedprocessshape.GongMarshallField(stage, "Name"))
	}
	if allocatedprocessshape.ExternalParticipant != allocatedprocessshapeOther.ExternalParticipant {
		diffs = append(diffs, allocatedprocessshape.GongMarshallField(stage, "ExternalParticipant"))
	}
	if allocatedprocessshape.Process != allocatedprocessshapeOther.Process {
		diffs = append(diffs, allocatedprocessshape.GongMarshallField(stage, "Process"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (allocatedresourceshape *AllocatedResourceShape) GongDiff(stage *Stage, allocatedresourceshapeOther *AllocatedResourceShape) (diffs []string) {
	// insertion point for field diffs
	if allocatedresourceshape.Name != allocatedresourceshapeOther.Name {
		diffs = append(diffs, allocatedresourceshape.GongMarshallField(stage, "Name"))
	}
	if allocatedresourceshape.Participant != allocatedresourceshapeOther.Participant {
		diffs = append(diffs, allocatedresourceshape.GongMarshallField(stage, "Participant"))
	}
	if allocatedresourceshape.ExternalParticipant != allocatedresourceshapeOther.ExternalParticipant {
		diffs = append(diffs, allocatedresourceshape.GongMarshallField(stage, "ExternalParticipant"))
	}
	if allocatedresourceshape.Resource != allocatedresourceshapeOther.Resource {
		diffs = append(diffs, allocatedresourceshape.GongMarshallField(stage, "Resource"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (controlflow *ControlFlow) GongDiff(stage *Stage, controlflowOther *ControlFlow) (diffs []string) {
	// insertion point for field diffs
	if controlflow.Name != controlflowOther.Name {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "Name"))
	}
	if ops := __gong__diffSliceOfPointers(stage, controlflow, "Datas", controlflowOther.Datas, controlflow.Datas); ops != "" {
		diffs = append(diffs, ops)
	}
	if controlflow.Description != controlflowOther.Description {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "Description"))
	}
	if controlflow.Guard != controlflowOther.Guard {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "Guard"))
	}
	if controlflow.ComputedPrefix != controlflowOther.ComputedPrefix {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "ComputedPrefix"))
	}
	if controlflow.IsExpanded != controlflowOther.IsExpanded {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "IsExpanded"))
	}
	if controlflow.Start != controlflowOther.Start {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "Start"))
	}
	if controlflow.End != controlflowOther.End {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "End"))
	}
	if controlflow.IsDatasNodeExpanded != controlflowOther.IsDatasNodeExpanded {
		diffs = append(diffs, controlflow.GongMarshallField(stage, "IsDatasNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (controlflowshape *ControlFlowShape) GongDiff(stage *Stage, controlflowshapeOther *ControlFlowShape) (diffs []string) {
	// insertion point for field diffs
	if controlflowshape.Name != controlflowshapeOther.Name {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "Name"))
	}
	if controlflowshape.ControlFlow != controlflowshapeOther.ControlFlow {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "ControlFlow"))
	}
	if controlflowshape.StartRatio != controlflowshapeOther.StartRatio {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "StartRatio"))
	}
	if controlflowshape.EndRatio != controlflowshapeOther.EndRatio {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "EndRatio"))
	}
	if controlflowshape.StartOrientation != controlflowshapeOther.StartOrientation {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "StartOrientation"))
	}
	if controlflowshape.EndOrientation != controlflowshapeOther.EndOrientation {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "EndOrientation"))
	}
	if controlflowshape.CornerOffsetRatio != controlflowshapeOther.CornerOffsetRatio {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if controlflowshape.IsHidden != controlflowshapeOther.IsHidden {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "IsHidden"))
	}
	if controlflowshape.IsPresentationOverridden != controlflowshapeOther.IsPresentationOverridden {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if controlflowshape.Stroke != controlflowshapeOther.Stroke {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "Stroke"))
	}
	if controlflowshape.StrokeWidth != controlflowshapeOther.StrokeWidth {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if controlflowshape.StrokeOpacity != controlflowshapeOther.StrokeOpacity {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if controlflowshape.StrokeDashArray != controlflowshapeOther.StrokeDashArray {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if controlflowshape.FontSize != controlflowshapeOther.FontSize {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "FontSize"))
	}
	if controlflowshape.FontColor != controlflowshapeOther.FontColor {
		diffs = append(diffs, controlflowshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (data *Data) GongDiff(stage *Stage, dataOther *Data) (diffs []string) {
	// insertion point for field diffs
	if data.Name != dataOther.Name {
		diffs = append(diffs, data.GongMarshallField(stage, "Name"))
	}
	if data.Acronym != dataOther.Acronym {
		diffs = append(diffs, data.GongMarshallField(stage, "Acronym"))
	}
	if data.Description != dataOther.Description {
		diffs = append(diffs, data.GongMarshallField(stage, "Description"))
	}
	if ops := __gong__diffSliceOfPointers(stage, data, "SubDatas", dataOther.SubDatas, data.SubDatas); ops != "" {
		diffs = append(diffs, ops)
	}
	if data.IsSubDatasNodeExpanded != dataOther.IsSubDatasNodeExpanded {
		diffs = append(diffs, data.GongMarshallField(stage, "IsSubDatasNodeExpanded"))
	}
	if data.ComputedPrefix != dataOther.ComputedPrefix {
		diffs = append(diffs, data.GongMarshallField(stage, "ComputedPrefix"))
	}
	if data.IsExpanded != dataOther.IsExpanded {
		diffs = append(diffs, data.GongMarshallField(stage, "IsExpanded"))
	}
	if data.SVG != dataOther.SVG {
		diffs = append(diffs, data.GongMarshallField(stage, "SVG"))
	}
	if data.IsSVG48x48 != dataOther.IsSVG48x48 {
		diffs = append(diffs, data.GongMarshallField(stage, "IsSVG48x48"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (dataflow *DataFlow) GongDiff(stage *Stage, dataflowOther *DataFlow) (diffs []string) {
	// insertion point for field diffs
	if dataflow.Name != dataflowOther.Name {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "Name"))
	}
	if ops := __gong__diffSliceOfPointers(stage, dataflow, "Datas", dataflowOther.Datas, dataflow.Datas); ops != "" {
		diffs = append(diffs, ops)
	}
	if dataflow.Description != dataflowOther.Description {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "Description"))
	}
	if dataflow.Direction != dataflowOther.Direction {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "Direction"))
	}
	if dataflow.ComputedPrefix != dataflowOther.ComputedPrefix {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "ComputedPrefix"))
	}
	if dataflow.IsExpanded != dataflowOther.IsExpanded {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "IsExpanded"))
	}
	if dataflow.Type != dataflowOther.Type {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "Type"))
	}
	if dataflow.StartTask != dataflowOther.StartTask {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "StartTask"))
	}
	if dataflow.EndTask != dataflowOther.EndTask {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "EndTask"))
	}
	if dataflow.StartParticipant != dataflowOther.StartParticipant {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "StartParticipant"))
	}
	if dataflow.EndParticipant != dataflowOther.EndParticipant {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "EndParticipant"))
	}
	if dataflow.StartDataStore != dataflowOther.StartDataStore {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "StartDataStore"))
	}
	if dataflow.EndDataStore != dataflowOther.EndDataStore {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "EndDataStore"))
	}
	if dataflow.IsDatasNodeExpanded != dataflowOther.IsDatasNodeExpanded {
		diffs = append(diffs, dataflow.GongMarshallField(stage, "IsDatasNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (dataflowshape *DataFlowShape) GongDiff(stage *Stage, dataflowshapeOther *DataFlowShape) (diffs []string) {
	// insertion point for field diffs
	if dataflowshape.Name != dataflowshapeOther.Name {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "Name"))
	}
	if dataflowshape.DataFlow != dataflowshapeOther.DataFlow {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "DataFlow"))
	}
	if dataflowshape.StartRatio != dataflowshapeOther.StartRatio {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "StartRatio"))
	}
	if dataflowshape.EndRatio != dataflowshapeOther.EndRatio {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "EndRatio"))
	}
	if dataflowshape.StartOrientation != dataflowshapeOther.StartOrientation {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "StartOrientation"))
	}
	if dataflowshape.EndOrientation != dataflowshapeOther.EndOrientation {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "EndOrientation"))
	}
	if dataflowshape.CornerOffsetRatio != dataflowshapeOther.CornerOffsetRatio {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if dataflowshape.IsHidden != dataflowshapeOther.IsHidden {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "IsHidden"))
	}
	if dataflowshape.IsPresentationOverridden != dataflowshapeOther.IsPresentationOverridden {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if dataflowshape.Stroke != dataflowshapeOther.Stroke {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "Stroke"))
	}
	if dataflowshape.StrokeWidth != dataflowshapeOther.StrokeWidth {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if dataflowshape.StrokeOpacity != dataflowshapeOther.StrokeOpacity {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if dataflowshape.StrokeDashArray != dataflowshapeOther.StrokeDashArray {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if dataflowshape.FontSize != dataflowshapeOther.FontSize {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "FontSize"))
	}
	if dataflowshape.FontColor != dataflowshapeOther.FontColor {
		diffs = append(diffs, dataflowshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (datashape *DataShape) GongDiff(stage *Stage, datashapeOther *DataShape) (diffs []string) {
	// insertion point for field diffs
	if datashape.Name != datashapeOther.Name {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Name"))
	}
	if datashape.Data != datashapeOther.Data {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Data"))
	}
	if datashape.DataFlow != datashapeOther.DataFlow {
		diffs = append(diffs, datashape.GongMarshallField(stage, "DataFlow"))
	}
	if datashape.ControlFlow != datashapeOther.ControlFlow {
		diffs = append(diffs, datashape.GongMarshallField(stage, "ControlFlow"))
	}
	if datashape.X != datashapeOther.X {
		diffs = append(diffs, datashape.GongMarshallField(stage, "X"))
	}
	if datashape.Y != datashapeOther.Y {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Y"))
	}
	if datashape.Width != datashapeOther.Width {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Width"))
	}
	if datashape.Height != datashapeOther.Height {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Height"))
	}
	if datashape.IsHidden != datashapeOther.IsHidden {
		diffs = append(diffs, datashape.GongMarshallField(stage, "IsHidden"))
	}
	if datashape.IsPresentationOverridden != datashapeOther.IsPresentationOverridden {
		diffs = append(diffs, datashape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if datashape.Color != datashapeOther.Color {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Color"))
	}
	if datashape.FillOpacity != datashapeOther.FillOpacity {
		diffs = append(diffs, datashape.GongMarshallField(stage, "FillOpacity"))
	}
	if datashape.Stroke != datashapeOther.Stroke {
		diffs = append(diffs, datashape.GongMarshallField(stage, "Stroke"))
	}
	if datashape.StrokeWidth != datashapeOther.StrokeWidth {
		diffs = append(diffs, datashape.GongMarshallField(stage, "StrokeWidth"))
	}
	if datashape.StrokeOpacity != datashapeOther.StrokeOpacity {
		diffs = append(diffs, datashape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if datashape.StrokeDashArray != datashapeOther.StrokeDashArray {
		diffs = append(diffs, datashape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if datashape.RX != datashapeOther.RX {
		diffs = append(diffs, datashape.GongMarshallField(stage, "RX"))
	}
	if datashape.FontSize != datashapeOther.FontSize {
		diffs = append(diffs, datashape.GongMarshallField(stage, "FontSize"))
	}
	if datashape.FontWeight != datashapeOther.FontWeight {
		diffs = append(diffs, datashape.GongMarshallField(stage, "FontWeight"))
	}
	if datashape.FontColor != datashapeOther.FontColor {
		diffs = append(diffs, datashape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (datastore *DataStore) GongDiff(stage *Stage, datastoreOther *DataStore) (diffs []string) {
	// insertion point for field diffs
	if datastore.Name != datastoreOther.Name {
		diffs = append(diffs, datastore.GongMarshallField(stage, "Name"))
	}
	if datastore.Acronym != datastoreOther.Acronym {
		diffs = append(diffs, datastore.GongMarshallField(stage, "Acronym"))
	}
	if datastore.Description != datastoreOther.Description {
		diffs = append(diffs, datastore.GongMarshallField(stage, "Description"))
	}
	if ops := __gong__diffSliceOfPointers(stage, datastore, "SubDataStores", datastoreOther.SubDataStores, datastore.SubDataStores); ops != "" {
		diffs = append(diffs, ops)
	}
	if datastore.IsSubDataStoresNodeExpanded != datastoreOther.IsSubDataStoresNodeExpanded {
		diffs = append(diffs, datastore.GongMarshallField(stage, "IsSubDataStoresNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, datastore, "Datas", datastoreOther.Datas, datastore.Datas); ops != "" {
		diffs = append(diffs, ops)
	}
	if datastore.IsDatasNodeExpanded != datastoreOther.IsDatasNodeExpanded {
		diffs = append(diffs, datastore.GongMarshallField(stage, "IsDatasNodeExpanded"))
	}
	if datastore.ComputedPrefix != datastoreOther.ComputedPrefix {
		diffs = append(diffs, datastore.GongMarshallField(stage, "ComputedPrefix"))
	}
	if datastore.IsExpanded != datastoreOther.IsExpanded {
		diffs = append(diffs, datastore.GongMarshallField(stage, "IsExpanded"))
	}
	if datastore.SVG != datastoreOther.SVG {
		diffs = append(diffs, datastore.GongMarshallField(stage, "SVG"))
	}
	if datastore.IsSVG48x48 != datastoreOther.IsSVG48x48 {
		diffs = append(diffs, datastore.GongMarshallField(stage, "IsSVG48x48"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (datastoreshape *DataStoreShape) GongDiff(stage *Stage, datastoreshapeOther *DataStoreShape) (diffs []string) {
	// insertion point for field diffs
	if datastoreshape.Name != datastoreshapeOther.Name {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "Name"))
	}
	if datastoreshape.DataStore != datastoreshapeOther.DataStore {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "DataStore"))
	}
	if datastoreshape.X != datastoreshapeOther.X {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "X"))
	}
	if datastoreshape.Y != datastoreshapeOther.Y {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "Y"))
	}
	if datastoreshape.Width != datastoreshapeOther.Width {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "Width"))
	}
	if datastoreshape.Height != datastoreshapeOther.Height {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "Height"))
	}
	if datastoreshape.IsHidden != datastoreshapeOther.IsHidden {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "IsHidden"))
	}
	if datastoreshape.IsPresentationOverridden != datastoreshapeOther.IsPresentationOverridden {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if datastoreshape.Color != datastoreshapeOther.Color {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "Color"))
	}
	if datastoreshape.FillOpacity != datastoreshapeOther.FillOpacity {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "FillOpacity"))
	}
	if datastoreshape.Stroke != datastoreshapeOther.Stroke {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "Stroke"))
	}
	if datastoreshape.StrokeWidth != datastoreshapeOther.StrokeWidth {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if datastoreshape.StrokeOpacity != datastoreshapeOther.StrokeOpacity {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if datastoreshape.StrokeDashArray != datastoreshapeOther.StrokeDashArray {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if datastoreshape.RX != datastoreshapeOther.RX {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "RX"))
	}
	if datastoreshape.FontSize != datastoreshapeOther.FontSize {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "FontSize"))
	}
	if datastoreshape.FontWeight != datastoreshapeOther.FontWeight {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "FontWeight"))
	}
	if datastoreshape.FontColor != datastoreshapeOther.FontColor {
		diffs = append(diffs, datastoreshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramprocess *DiagramProcess) GongDiff(stage *Stage, diagramprocessOther *DiagramProcess) (diffs []string) {
	// insertion point for field diffs
	if diagramprocess.Name != diagramprocessOther.Name {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "Name"))
	}
	if diagramprocess.Description != diagramprocessOther.Description {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "Description"))
	}
	if diagramprocess.ComputedPrefix != diagramprocessOther.ComputedPrefix {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagramprocess.IsExpanded != diagramprocessOther.IsExpanded {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsExpanded"))
	}
	if diagramprocess.IsChecked != diagramprocessOther.IsChecked {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsChecked"))
	}
	if diagramprocess.IsEditable_ != diagramprocessOther.IsEditable_ {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsEditable_"))
	}
	if diagramprocess.IsShowPrefix != diagramprocessOther.IsShowPrefix {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagramprocess.IsShowPivotCorrespondences != diagramprocessOther.IsShowPivotCorrespondences {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsShowPivotCorrespondences"))
	}
	if diagramprocess.DefaultBoxWidth != diagramprocessOther.DefaultBoxWidth {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagramprocess.DefaultBoxHeigth != diagramprocessOther.DefaultBoxHeigth {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if diagramprocess.Width != diagramprocessOther.Width {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "Width"))
	}
	if diagramprocess.Height != diagramprocessOther.Height {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "Height"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "Process_Shapes", diagramprocessOther.Process_Shapes, diagramprocess.Process_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramprocess.IsProcesssNodeExpanded != diagramprocessOther.IsProcesssNodeExpanded {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsProcesssNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ProcesssWhoseNodeIsExpanded", diagramprocessOther.ProcesssWhoseNodeIsExpanded, diagramprocess.ProcesssWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "Participant_Shapes", diagramprocessOther.Participant_Shapes, diagramprocess.Participant_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramprocess.IsParticipantsNodeExpanded != diagramprocessOther.IsParticipantsNodeExpanded {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsParticipantsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ParticipantWhoseNodeIsExpanded", diagramprocessOther.ParticipantWhoseNodeIsExpanded, diagramprocess.ParticipantWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ExternalParticipant_Shapes", diagramprocessOther.ExternalParticipant_Shapes, diagramprocess.ExternalParticipant_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramprocess.IsExternalParticipantsNodeExpanded != diagramprocessOther.IsExternalParticipantsNodeExpanded {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsExternalParticipantsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ExternalParticipantWhoseNodeIsExpanded", diagramprocessOther.ExternalParticipantWhoseNodeIsExpanded, diagramprocess.ExternalParticipantWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded", diagramprocessOther.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, diagramprocess.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded", diagramprocessOther.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, diagramprocess.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "TasksWhoseNodeIsExpanded", diagramprocessOther.TasksWhoseNodeIsExpanded, diagramprocess.TasksWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "Task_Shapes", diagramprocessOther.Task_Shapes, diagramprocess.Task_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ControlFlowsWhoseNodeIsExpanded", diagramprocessOther.ControlFlowsWhoseNodeIsExpanded, diagramprocess.ControlFlowsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ControlFlow_Shapes", diagramprocessOther.ControlFlow_Shapes, diagramprocess.ControlFlow_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataFlowsWhoseNodeIsExpanded", diagramprocessOther.DataFlowsWhoseNodeIsExpanded, diagramprocess.DataFlowsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataFlow_Shapes", diagramprocessOther.DataFlow_Shapes, diagramprocess.DataFlow_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DatasWhoseNodeIsExpanded", diagramprocessOther.DatasWhoseNodeIsExpanded, diagramprocess.DatasWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "Data_Shapes", diagramprocessOther.Data_Shapes, diagramprocess.Data_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataFlowsWhoseDataNodeIsExpanded", diagramprocessOther.DataFlowsWhoseDataNodeIsExpanded, diagramprocess.DataFlowsWhoseDataNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "ControlFlowsWhoseDataNodeIsExpanded", diagramprocessOther.ControlFlowsWhoseDataNodeIsExpanded, diagramprocess.ControlFlowsWhoseDataNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataStore_Shapes", diagramprocessOther.DataStore_Shapes, diagramprocess.DataStore_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataStoresWhoseNodeIsExpanded", diagramprocessOther.DataStoresWhoseNodeIsExpanded, diagramprocess.DataStoresWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramprocess.IsDataStoresNodeExpanded != diagramprocessOther.IsDataStoresNodeExpanded {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsDataStoresNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataStoresWhoseOutDataFlowsNodeIsExpanded", diagramprocessOther.DataStoresWhoseOutDataFlowsNodeIsExpanded, diagramprocess.DataStoresWhoseOutDataFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "DataStoresWhoseInDataFlowsNodeIsExpanded", diagramprocessOther.DataStoresWhoseInDataFlowsNodeIsExpanded, diagramprocess.DataStoresWhoseInDataFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "AllocatedResourcesWhoseNodeIsExpanded", diagramprocessOther.AllocatedResourcesWhoseNodeIsExpanded, diagramprocess.AllocatedResourcesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "AllocatedResourceShapes", diagramprocessOther.AllocatedResourceShapes, diagramprocess.AllocatedResourceShapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "AllocatedProcessesWhoseNodeIsExpanded", diagramprocessOther.AllocatedProcessesWhoseNodeIsExpanded, diagramprocess.AllocatedProcessesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "AllocatedProcessShapes", diagramprocessOther.AllocatedProcessShapes, diagramprocess.AllocatedProcessShapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "Note_Shapes", diagramprocessOther.Note_Shapes, diagramprocess.Note_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "NotesWhoseNodeIsExpanded", diagramprocessOther.NotesWhoseNodeIsExpanded, diagramprocess.NotesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramprocess.IsNotesNodeExpanded != diagramprocessOther.IsNotesNodeExpanded {
		diffs = append(diffs, diagramprocess.GongMarshallField(stage, "IsNotesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "NoteTaskShapes", diagramprocessOther.NoteTaskShapes, diagramprocess.NoteTaskShapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "NoteDataFlowShapes", diagramprocessOther.NoteDataFlowShapes, diagramprocess.NoteDataFlowShapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocess, "NoteControlFlowShapes", diagramprocessOther.NoteControlFlowShapes, diagramprocess.NoteControlFlowShapes); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (externalparticipant *ExternalParticipant) GongDiff(stage *Stage, externalparticipantOther *ExternalParticipant) (diffs []string) {
	// insertion point for field diffs
	if externalparticipant.Name != externalparticipantOther.Name {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "Name"))
	}
	if externalparticipant.IsProcessResource != externalparticipantOther.IsProcessResource {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "IsProcessResource"))
	}
	if externalparticipant.Description != externalparticipantOther.Description {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "Description"))
	}
	if externalparticipant.SVG != externalparticipantOther.SVG {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "SVG"))
	}
	if externalparticipant.IsSVG48x48 != externalparticipantOther.IsSVG48x48 {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "IsSVG48x48"))
	}
	if ops := __gong__diffSliceOfPointers(stage, externalparticipant, "Resources", externalparticipantOther.Resources, externalparticipant.Resources); ops != "" {
		diffs = append(diffs, ops)
	}
	if externalparticipant.IsResourcesNodeExpanded != externalparticipantOther.IsResourcesNodeExpanded {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "IsResourcesNodeExpanded"))
	}
	if externalparticipant.ComputedPrefix != externalparticipantOther.ComputedPrefix {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "ComputedPrefix"))
	}
	if externalparticipant.IsExpanded != externalparticipantOther.IsExpanded {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "IsExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, externalparticipant, "Processes", externalparticipantOther.Processes, externalparticipant.Processes); ops != "" {
		diffs = append(diffs, ops)
	}
	if externalparticipant.IsProcessesNodeExpanded != externalparticipantOther.IsProcessesNodeExpanded {
		diffs = append(diffs, externalparticipant.GongMarshallField(stage, "IsProcessesNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (externalparticipantshape *ExternalParticipantShape) GongDiff(stage *Stage, externalparticipantshapeOther *ExternalParticipantShape) (diffs []string) {
	// insertion point for field diffs
	if externalparticipantshape.Name != externalparticipantshapeOther.Name {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "Name"))
	}
	if externalparticipantshape.ExternalParticipant != externalparticipantshapeOther.ExternalParticipant {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "ExternalParticipant"))
	}
	if externalparticipantshape.IsExpanded != externalparticipantshapeOther.IsExpanded {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "IsExpanded"))
	}
	if externalparticipantshape.X != externalparticipantshapeOther.X {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "X"))
	}
	if externalparticipantshape.Y != externalparticipantshapeOther.Y {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "Y"))
	}
	if externalparticipantshape.Width != externalparticipantshapeOther.Width {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "Width"))
	}
	if externalparticipantshape.Height != externalparticipantshapeOther.Height {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "Height"))
	}
	if externalparticipantshape.IsHidden != externalparticipantshapeOther.IsHidden {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "IsHidden"))
	}
	if externalparticipantshape.IsPresentationOverridden != externalparticipantshapeOther.IsPresentationOverridden {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if externalparticipantshape.Color != externalparticipantshapeOther.Color {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "Color"))
	}
	if externalparticipantshape.FillOpacity != externalparticipantshapeOther.FillOpacity {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "FillOpacity"))
	}
	if externalparticipantshape.Stroke != externalparticipantshapeOther.Stroke {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "Stroke"))
	}
	if externalparticipantshape.StrokeWidth != externalparticipantshapeOther.StrokeWidth {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if externalparticipantshape.StrokeOpacity != externalparticipantshapeOther.StrokeOpacity {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if externalparticipantshape.StrokeDashArray != externalparticipantshapeOther.StrokeDashArray {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if externalparticipantshape.RX != externalparticipantshapeOther.RX {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "RX"))
	}
	if externalparticipantshape.FontSize != externalparticipantshapeOther.FontSize {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "FontSize"))
	}
	if externalparticipantshape.FontWeight != externalparticipantshapeOther.FontWeight {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "FontWeight"))
	}
	if externalparticipantshape.FontColor != externalparticipantshapeOther.FontColor {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "FontColor"))
	}
	if externalparticipantshape.TailHeigth != externalparticipantshapeOther.TailHeigth {
		diffs = append(diffs, externalparticipantshape.GongMarshallField(stage, "TailHeigth"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (library *Library) GongDiff(stage *Stage, libraryOther *Library) (diffs []string) {
	// insertion point for field diffs
	if library.Name != libraryOther.Name {
		diffs = append(diffs, library.GongMarshallField(stage, "Name"))
	}
	if library.Description != libraryOther.Description {
		diffs = append(diffs, library.GongMarshallField(stage, "Description"))
	}
	if library.ComputedPrefix != libraryOther.ComputedPrefix {
		diffs = append(diffs, library.GongMarshallField(stage, "ComputedPrefix"))
	}
	if library.IsExpanded != libraryOther.IsExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsExpanded"))
	}
	if library.IsRootLibrary != libraryOther.IsRootLibrary {
		diffs = append(diffs, library.GongMarshallField(stage, "IsRootLibrary"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibraries", libraryOther.SubLibraries, library.SubLibraries); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsSubLibrariesNodeExpanded != libraryOther.IsSubLibrariesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibrariesWhoseNodeIsExpanded", libraryOther.SubLibrariesWhoseNodeIsExpanded, library.SubLibrariesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.NbPixPerCharacter != libraryOther.NbPixPerCharacter {
		diffs = append(diffs, library.GongMarshallField(stage, "NbPixPerCharacter"))
	}
	if library.LogoSVGFile != libraryOther.LogoSVGFile {
		diffs = append(diffs, library.GongMarshallField(stage, "LogoSVGFile"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RootProcesses", libraryOther.RootProcesses, library.RootProcesses); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsProcessesNodeExpanded != libraryOther.IsProcessesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsProcessesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ProcesssWhoseNodeIsExpanded", libraryOther.ProcesssWhoseNodeIsExpanded, library.ProcesssWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RootDataFlows", libraryOther.RootDataFlows, library.RootDataFlows); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDataFlowsNodeExpanded != libraryOther.IsDataFlowsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDataFlowsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DataFlowsWhoseNodeIsExpanded", libraryOther.DataFlowsWhoseNodeIsExpanded, library.DataFlowsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ControlFlowsWhoseNodeIsExpanded", libraryOther.ControlFlowsWhoseNodeIsExpanded, library.ControlFlowsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RootDatas", libraryOther.RootDatas, library.RootDatas); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDatasNodeExpanded != libraryOther.IsDatasNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDatasNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DatasWhoseNodeIsExpanded", libraryOther.DatasWhoseNodeIsExpanded, library.DatasWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RootDataStores", libraryOther.RootDataStores, library.RootDataStores); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDataStoresNodeExpanded != libraryOther.IsDataStoresNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDataStoresNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DataStoresWhoseNodeIsExpanded", libraryOther.DataStoresWhoseNodeIsExpanded, library.DataStoresWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RootResources", libraryOther.RootResources, library.RootResources); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsResourcesNodeExpanded != libraryOther.IsResourcesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsResourcesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ResourcesWhoseNodeIsExpanded", libraryOther.ResourcesWhoseNodeIsExpanded, library.ResourcesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ParticipantsWhoseNodeIsExpanded", libraryOther.ParticipantsWhoseNodeIsExpanded, library.ParticipantsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ExternalParticipantsWhoseNodeIsExpanded", libraryOther.ExternalParticipantsWhoseNodeIsExpanded, library.ExternalParticipantsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RootNotes", libraryOther.RootNotes, library.RootNotes); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsNotesNodeExpanded != libraryOther.IsNotesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsNotesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "NotesWhoseNodeIsExpanded", libraryOther.NotesWhoseNodeIsExpanded, library.NotesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsExpandedTmp != libraryOther.IsExpandedTmp {
		diffs = append(diffs, library.GongMarshallField(stage, "IsExpandedTmp"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (note *Note) GongDiff(stage *Stage, noteOther *Note) (diffs []string) {
	// insertion point for field diffs
	if note.Name != noteOther.Name {
		diffs = append(diffs, note.GongMarshallField(stage, "Name"))
	}
	if note.Description != noteOther.Description {
		diffs = append(diffs, note.GongMarshallField(stage, "Description"))
	}
	if note.ComputedPrefix != noteOther.ComputedPrefix {
		diffs = append(diffs, note.GongMarshallField(stage, "ComputedPrefix"))
	}
	if note.IsExpanded != noteOther.IsExpanded {
		diffs = append(diffs, note.GongMarshallField(stage, "IsExpanded"))
	}
	if note.IsTasksNodeExpanded != noteOther.IsTasksNodeExpanded {
		diffs = append(diffs, note.GongMarshallField(stage, "IsTasksNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, note, "Tasks", noteOther.Tasks, note.Tasks); ops != "" {
		diffs = append(diffs, ops)
	}
	if note.IsDataFlowsNodeExpanded != noteOther.IsDataFlowsNodeExpanded {
		diffs = append(diffs, note.GongMarshallField(stage, "IsDataFlowsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, note, "DataFlows", noteOther.DataFlows, note.DataFlows); ops != "" {
		diffs = append(diffs, ops)
	}
	if note.IsControlFlowsNodeExpanded != noteOther.IsControlFlowsNodeExpanded {
		diffs = append(diffs, note.GongMarshallField(stage, "IsControlFlowsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, note, "ControlFlows", noteOther.ControlFlows, note.ControlFlows); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (notecontrolflowshape *NoteControlFlowShape) GongDiff(stage *Stage, notecontrolflowshapeOther *NoteControlFlowShape) (diffs []string) {
	// insertion point for field diffs
	if notecontrolflowshape.Name != notecontrolflowshapeOther.Name {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "Name"))
	}
	if notecontrolflowshape.Note != notecontrolflowshapeOther.Note {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "Note"))
	}
	if notecontrolflowshape.ControlFlow != notecontrolflowshapeOther.ControlFlow {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "ControlFlow"))
	}
	if notecontrolflowshape.StartRatio != notecontrolflowshapeOther.StartRatio {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "StartRatio"))
	}
	if notecontrolflowshape.EndRatio != notecontrolflowshapeOther.EndRatio {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "EndRatio"))
	}
	if notecontrolflowshape.StartOrientation != notecontrolflowshapeOther.StartOrientation {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "StartOrientation"))
	}
	if notecontrolflowshape.EndOrientation != notecontrolflowshapeOther.EndOrientation {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "EndOrientation"))
	}
	if notecontrolflowshape.CornerOffsetRatio != notecontrolflowshapeOther.CornerOffsetRatio {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if notecontrolflowshape.IsHidden != notecontrolflowshapeOther.IsHidden {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "IsHidden"))
	}
	if notecontrolflowshape.IsPresentationOverridden != notecontrolflowshapeOther.IsPresentationOverridden {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if notecontrolflowshape.Stroke != notecontrolflowshapeOther.Stroke {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "Stroke"))
	}
	if notecontrolflowshape.StrokeWidth != notecontrolflowshapeOther.StrokeWidth {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if notecontrolflowshape.StrokeOpacity != notecontrolflowshapeOther.StrokeOpacity {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if notecontrolflowshape.StrokeDashArray != notecontrolflowshapeOther.StrokeDashArray {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if notecontrolflowshape.FontSize != notecontrolflowshapeOther.FontSize {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "FontSize"))
	}
	if notecontrolflowshape.FontColor != notecontrolflowshapeOther.FontColor {
		diffs = append(diffs, notecontrolflowshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (notedataflowshape *NoteDataFlowShape) GongDiff(stage *Stage, notedataflowshapeOther *NoteDataFlowShape) (diffs []string) {
	// insertion point for field diffs
	if notedataflowshape.Name != notedataflowshapeOther.Name {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "Name"))
	}
	if notedataflowshape.Note != notedataflowshapeOther.Note {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "Note"))
	}
	if notedataflowshape.DataFlow != notedataflowshapeOther.DataFlow {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "DataFlow"))
	}
	if notedataflowshape.StartRatio != notedataflowshapeOther.StartRatio {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "StartRatio"))
	}
	if notedataflowshape.EndRatio != notedataflowshapeOther.EndRatio {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "EndRatio"))
	}
	if notedataflowshape.StartOrientation != notedataflowshapeOther.StartOrientation {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "StartOrientation"))
	}
	if notedataflowshape.EndOrientation != notedataflowshapeOther.EndOrientation {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "EndOrientation"))
	}
	if notedataflowshape.CornerOffsetRatio != notedataflowshapeOther.CornerOffsetRatio {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if notedataflowshape.IsHidden != notedataflowshapeOther.IsHidden {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "IsHidden"))
	}
	if notedataflowshape.IsPresentationOverridden != notedataflowshapeOther.IsPresentationOverridden {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if notedataflowshape.Stroke != notedataflowshapeOther.Stroke {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "Stroke"))
	}
	if notedataflowshape.StrokeWidth != notedataflowshapeOther.StrokeWidth {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if notedataflowshape.StrokeOpacity != notedataflowshapeOther.StrokeOpacity {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if notedataflowshape.StrokeDashArray != notedataflowshapeOther.StrokeDashArray {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if notedataflowshape.FontSize != notedataflowshapeOther.FontSize {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "FontSize"))
	}
	if notedataflowshape.FontColor != notedataflowshapeOther.FontColor {
		diffs = append(diffs, notedataflowshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (noteshape *NoteShape) GongDiff(stage *Stage, noteshapeOther *NoteShape) (diffs []string) {
	// insertion point for field diffs
	if noteshape.Name != noteshapeOther.Name {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Name"))
	}
	if noteshape.Note != noteshapeOther.Note {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Note"))
	}
	if noteshape.X != noteshapeOther.X {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "X"))
	}
	if noteshape.Y != noteshapeOther.Y {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Y"))
	}
	if noteshape.Width != noteshapeOther.Width {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Width"))
	}
	if noteshape.Height != noteshapeOther.Height {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Height"))
	}
	if noteshape.IsHidden != noteshapeOther.IsHidden {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "IsHidden"))
	}
	if noteshape.IsPresentationOverridden != noteshapeOther.IsPresentationOverridden {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if noteshape.Color != noteshapeOther.Color {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Color"))
	}
	if noteshape.FillOpacity != noteshapeOther.FillOpacity {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "FillOpacity"))
	}
	if noteshape.Stroke != noteshapeOther.Stroke {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "Stroke"))
	}
	if noteshape.StrokeWidth != noteshapeOther.StrokeWidth {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if noteshape.StrokeOpacity != noteshapeOther.StrokeOpacity {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if noteshape.StrokeDashArray != noteshapeOther.StrokeDashArray {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if noteshape.RX != noteshapeOther.RX {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "RX"))
	}
	if noteshape.FontSize != noteshapeOther.FontSize {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "FontSize"))
	}
	if noteshape.FontWeight != noteshapeOther.FontWeight {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "FontWeight"))
	}
	if noteshape.FontColor != noteshapeOther.FontColor {
		diffs = append(diffs, noteshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (notetaskshape *NoteTaskShape) GongDiff(stage *Stage, notetaskshapeOther *NoteTaskShape) (diffs []string) {
	// insertion point for field diffs
	if notetaskshape.Name != notetaskshapeOther.Name {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "Name"))
	}
	if notetaskshape.Note != notetaskshapeOther.Note {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "Note"))
	}
	if notetaskshape.Task != notetaskshapeOther.Task {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "Task"))
	}
	if notetaskshape.StartRatio != notetaskshapeOther.StartRatio {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "StartRatio"))
	}
	if notetaskshape.EndRatio != notetaskshapeOther.EndRatio {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "EndRatio"))
	}
	if notetaskshape.StartOrientation != notetaskshapeOther.StartOrientation {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "StartOrientation"))
	}
	if notetaskshape.EndOrientation != notetaskshapeOther.EndOrientation {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "EndOrientation"))
	}
	if notetaskshape.CornerOffsetRatio != notetaskshapeOther.CornerOffsetRatio {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if notetaskshape.IsHidden != notetaskshapeOther.IsHidden {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "IsHidden"))
	}
	if notetaskshape.IsPresentationOverridden != notetaskshapeOther.IsPresentationOverridden {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if notetaskshape.Stroke != notetaskshapeOther.Stroke {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "Stroke"))
	}
	if notetaskshape.StrokeWidth != notetaskshapeOther.StrokeWidth {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if notetaskshape.StrokeOpacity != notetaskshapeOther.StrokeOpacity {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if notetaskshape.StrokeDashArray != notetaskshapeOther.StrokeDashArray {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if notetaskshape.FontSize != notetaskshapeOther.FontSize {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "FontSize"))
	}
	if notetaskshape.FontColor != notetaskshapeOther.FontColor {
		diffs = append(diffs, notetaskshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (participant *Participant) GongDiff(stage *Stage, participantOther *Participant) (diffs []string) {
	// insertion point for field diffs
	if participant.Name != participantOther.Name {
		diffs = append(diffs, participant.GongMarshallField(stage, "Name"))
	}
	if participant.IsProcessResource != participantOther.IsProcessResource {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsProcessResource"))
	}
	if participant.Description != participantOther.Description {
		diffs = append(diffs, participant.GongMarshallField(stage, "Description"))
	}
	if participant.SVG != participantOther.SVG {
		diffs = append(diffs, participant.GongMarshallField(stage, "SVG"))
	}
	if participant.IsSVG48x48 != participantOther.IsSVG48x48 {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsSVG48x48"))
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "Resources", participantOther.Resources, participant.Resources); ops != "" {
		diffs = append(diffs, ops)
	}
	if participant.IsResourcesNodeExpanded != participantOther.IsResourcesNodeExpanded {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsResourcesNodeExpanded"))
	}
	if participant.ComputedPrefix != participantOther.ComputedPrefix {
		diffs = append(diffs, participant.GongMarshallField(stage, "ComputedPrefix"))
	}
	if participant.IsExpanded != participantOther.IsExpanded {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsExpanded"))
	}
	if participant.IsTasksNodeExpanded != participantOther.IsTasksNodeExpanded {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsTasksNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "Tasks", participantOther.Tasks, participant.Tasks); ops != "" {
		diffs = append(diffs, ops)
	}
	if participant.IsControlFlowsNodeExpanded != participantOther.IsControlFlowsNodeExpanded {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsControlFlowsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "ControlFlows", participantOther.ControlFlows, participant.ControlFlows); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "TaskWhoseOutControlFlowsNodeIsExpanded", participantOther.TaskWhoseOutControlFlowsNodeIsExpanded, participant.TaskWhoseOutControlFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "TaskWhoseInControlFlowsNodeIsExpanded", participantOther.TaskWhoseInControlFlowsNodeIsExpanded, participant.TaskWhoseInControlFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if participant.IsDataFlowsNodeExpanded != participantOther.IsDataFlowsNodeExpanded {
		diffs = append(diffs, participant.GongMarshallField(stage, "IsDataFlowsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "TaskWhoseOutDataFlowsNodeIsExpanded", participantOther.TaskWhoseOutDataFlowsNodeIsExpanded, participant.TaskWhoseOutDataFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, participant, "TaskWhoseInDataFlowsNodeIsExpanded", participantOther.TaskWhoseInDataFlowsNodeIsExpanded, participant.TaskWhoseInDataFlowsNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (participantshape *ParticipantShape) GongDiff(stage *Stage, participantshapeOther *ParticipantShape) (diffs []string) {
	// insertion point for field diffs
	if participantshape.Name != participantshapeOther.Name {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Name"))
	}
	if participantshape.Participant != participantshapeOther.Participant {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Participant"))
	}
	if participantshape.IsExpanded != participantshapeOther.IsExpanded {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "IsExpanded"))
	}
	if participantshape.X != participantshapeOther.X {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "X"))
	}
	if participantshape.Y != participantshapeOther.Y {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Y"))
	}
	if participantshape.Width != participantshapeOther.Width {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Width"))
	}
	if participantshape.Height != participantshapeOther.Height {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Height"))
	}
	if participantshape.IsHidden != participantshapeOther.IsHidden {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "IsHidden"))
	}
	if participantshape.IsPresentationOverridden != participantshapeOther.IsPresentationOverridden {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if participantshape.Color != participantshapeOther.Color {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Color"))
	}
	if participantshape.FillOpacity != participantshapeOther.FillOpacity {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "FillOpacity"))
	}
	if participantshape.Stroke != participantshapeOther.Stroke {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "Stroke"))
	}
	if participantshape.StrokeWidth != participantshapeOther.StrokeWidth {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if participantshape.StrokeOpacity != participantshapeOther.StrokeOpacity {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if participantshape.StrokeDashArray != participantshapeOther.StrokeDashArray {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if participantshape.RX != participantshapeOther.RX {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "RX"))
	}
	if participantshape.FontSize != participantshapeOther.FontSize {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "FontSize"))
	}
	if participantshape.FontWeight != participantshapeOther.FontWeight {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "FontWeight"))
	}
	if participantshape.FontColor != participantshapeOther.FontColor {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "FontColor"))
	}
	if participantshape.WidthWeight != participantshapeOther.WidthWeight {
		diffs = append(diffs, participantshape.GongMarshallField(stage, "WidthWeight"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (process *Process) GongDiff(stage *Stage, processOther *Process) (diffs []string) {
	// insertion point for field diffs
	if process.Name != processOther.Name {
		diffs = append(diffs, process.GongMarshallField(stage, "Name"))
	}
	if process.Description != processOther.Description {
		diffs = append(diffs, process.GongMarshallField(stage, "Description"))
	}
	if process.ComputedPrefix != processOther.ComputedPrefix {
		diffs = append(diffs, process.GongMarshallField(stage, "ComputedPrefix"))
	}
	if process.IsExpanded != processOther.IsExpanded {
		diffs = append(diffs, process.GongMarshallField(stage, "IsExpanded"))
	}
	if process.SVG != processOther.SVG {
		diffs = append(diffs, process.GongMarshallField(stage, "SVG"))
	}
	if process.IsSVG48x48 != processOther.IsSVG48x48 {
		diffs = append(diffs, process.GongMarshallField(stage, "IsSVG48x48"))
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "DiagramProcesss", processOther.DiagramProcesss, process.DiagramProcesss); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "DiagramProcessWhoseNodeIsExpanded", processOther.DiagramProcessWhoseNodeIsExpanded, process.DiagramProcessWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if process.IsSubProcessNodeExpanded != processOther.IsSubProcessNodeExpanded {
		diffs = append(diffs, process.GongMarshallField(stage, "IsSubProcessNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "SubProcesses", processOther.SubProcesses, process.SubProcesses); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "Participants", processOther.Participants, process.Participants); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "ParticipantWhoseNodeIsExpanded", processOther.ParticipantWhoseNodeIsExpanded, process.ParticipantWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "DataFlows", processOther.DataFlows, process.DataFlows); ops != "" {
		diffs = append(diffs, ops)
	}
	if process.IsDataFlowsNodeExpanded != processOther.IsDataFlowsNodeExpanded {
		diffs = append(diffs, process.GongMarshallField(stage, "IsDataFlowsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "ExternalParticipants", processOther.ExternalParticipants, process.ExternalParticipants); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, process, "ExternalParticipantWhoseNodeIsExpanded", processOther.ExternalParticipantWhoseNodeIsExpanded, process.ExternalParticipantWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (processshape *ProcessShape) GongDiff(stage *Stage, processshapeOther *ProcessShape) (diffs []string) {
	// insertion point for field diffs
	if processshape.Name != processshapeOther.Name {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Name"))
	}
	if processshape.Process != processshapeOther.Process {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Process"))
	}
	if processshape.IsExpanded != processshapeOther.IsExpanded {
		diffs = append(diffs, processshape.GongMarshallField(stage, "IsExpanded"))
	}
	if processshape.X != processshapeOther.X {
		diffs = append(diffs, processshape.GongMarshallField(stage, "X"))
	}
	if processshape.Y != processshapeOther.Y {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Y"))
	}
	if processshape.Width != processshapeOther.Width {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Width"))
	}
	if processshape.Height != processshapeOther.Height {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Height"))
	}
	if processshape.IsHidden != processshapeOther.IsHidden {
		diffs = append(diffs, processshape.GongMarshallField(stage, "IsHidden"))
	}
	if processshape.IsPresentationOverridden != processshapeOther.IsPresentationOverridden {
		diffs = append(diffs, processshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if processshape.Color != processshapeOther.Color {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Color"))
	}
	if processshape.FillOpacity != processshapeOther.FillOpacity {
		diffs = append(diffs, processshape.GongMarshallField(stage, "FillOpacity"))
	}
	if processshape.Stroke != processshapeOther.Stroke {
		diffs = append(diffs, processshape.GongMarshallField(stage, "Stroke"))
	}
	if processshape.StrokeWidth != processshapeOther.StrokeWidth {
		diffs = append(diffs, processshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if processshape.StrokeOpacity != processshapeOther.StrokeOpacity {
		diffs = append(diffs, processshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if processshape.StrokeDashArray != processshapeOther.StrokeDashArray {
		diffs = append(diffs, processshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if processshape.RX != processshapeOther.RX {
		diffs = append(diffs, processshape.GongMarshallField(stage, "RX"))
	}
	if processshape.FontSize != processshapeOther.FontSize {
		diffs = append(diffs, processshape.GongMarshallField(stage, "FontSize"))
	}
	if processshape.FontWeight != processshapeOther.FontWeight {
		diffs = append(diffs, processshape.GongMarshallField(stage, "FontWeight"))
	}
	if processshape.FontColor != processshapeOther.FontColor {
		diffs = append(diffs, processshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (resource *Resource) GongDiff(stage *Stage, resourceOther *Resource) (diffs []string) {
	// insertion point for field diffs
	if resource.Name != resourceOther.Name {
		diffs = append(diffs, resource.GongMarshallField(stage, "Name"))
	}
	if resource.Acronym != resourceOther.Acronym {
		diffs = append(diffs, resource.GongMarshallField(stage, "Acronym"))
	}
	if resource.Description != resourceOther.Description {
		diffs = append(diffs, resource.GongMarshallField(stage, "Description"))
	}
	if ops := __gong__diffSliceOfPointers(stage, resource, "SubResources", resourceOther.SubResources, resource.SubResources); ops != "" {
		diffs = append(diffs, ops)
	}
	if resource.IsSubResourcesNodeExpanded != resourceOther.IsSubResourcesNodeExpanded {
		diffs = append(diffs, resource.GongMarshallField(stage, "IsSubResourcesNodeExpanded"))
	}
	if resource.ComputedPrefix != resourceOther.ComputedPrefix {
		diffs = append(diffs, resource.GongMarshallField(stage, "ComputedPrefix"))
	}
	if resource.IsExpanded != resourceOther.IsExpanded {
		diffs = append(diffs, resource.GongMarshallField(stage, "IsExpanded"))
	}
	if resource.SVG != resourceOther.SVG {
		diffs = append(diffs, resource.GongMarshallField(stage, "SVG"))
	}
	if resource.IsSVG48x48 != resourceOther.IsSVG48x48 {
		diffs = append(diffs, resource.GongMarshallField(stage, "IsSVG48x48"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (task *Task) GongDiff(stage *Stage, taskOther *Task) (diffs []string) {
	// insertion point for field diffs
	if task.Name != taskOther.Name {
		diffs = append(diffs, task.GongMarshallField(stage, "Name"))
	}
	if task.Description != taskOther.Description {
		diffs = append(diffs, task.GongMarshallField(stage, "Description"))
	}
	if task.ComputedPrefix != taskOther.ComputedPrefix {
		diffs = append(diffs, task.GongMarshallField(stage, "ComputedPrefix"))
	}
	if task.IsExpanded != taskOther.IsExpanded {
		diffs = append(diffs, task.GongMarshallField(stage, "IsExpanded"))
	}
	if task.IsStartTask != taskOther.IsStartTask {
		diffs = append(diffs, task.GongMarshallField(stage, "IsStartTask"))
	}
	if task.IsEndTask != taskOther.IsEndTask {
		diffs = append(diffs, task.GongMarshallField(stage, "IsEndTask"))
	}
	if task.IsForkJoin != taskOther.IsForkJoin {
		diffs = append(diffs, task.GongMarshallField(stage, "IsForkJoin"))
	}
	if task.IsDecisionNode != taskOther.IsDecisionNode {
		diffs = append(diffs, task.GongMarshallField(stage, "IsDecisionNode"))
	}
	if task.Type != taskOther.Type {
		diffs = append(diffs, task.GongMarshallField(stage, "Type"))
	}
	if task.IsTaskNameNotProcessName != taskOther.IsTaskNameNotProcessName {
		diffs = append(diffs, task.GongMarshallField(stage, "IsTaskNameNotProcessName"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (taskshape *TaskShape) GongDiff(stage *Stage, taskshapeOther *TaskShape) (diffs []string) {
	// insertion point for field diffs
	if taskshape.Name != taskshapeOther.Name {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Name"))
	}
	if taskshape.Task != taskshapeOther.Task {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Task"))
	}
	if taskshape.IsExpanded != taskshapeOther.IsExpanded {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "IsExpanded"))
	}
	if taskshape.IsVertical != taskshapeOther.IsVertical {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "IsVertical"))
	}
	if taskshape.IsNameDisplayed != taskshapeOther.IsNameDisplayed {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "IsNameDisplayed"))
	}
	if taskshape.X != taskshapeOther.X {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "X"))
	}
	if taskshape.Y != taskshapeOther.Y {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Y"))
	}
	if taskshape.Width != taskshapeOther.Width {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Width"))
	}
	if taskshape.Height != taskshapeOther.Height {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Height"))
	}
	if taskshape.IsHidden != taskshapeOther.IsHidden {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "IsHidden"))
	}
	if taskshape.IsPresentationOverridden != taskshapeOther.IsPresentationOverridden {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if taskshape.Color != taskshapeOther.Color {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Color"))
	}
	if taskshape.FillOpacity != taskshapeOther.FillOpacity {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "FillOpacity"))
	}
	if taskshape.Stroke != taskshapeOther.Stroke {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "Stroke"))
	}
	if taskshape.StrokeWidth != taskshapeOther.StrokeWidth {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if taskshape.StrokeOpacity != taskshapeOther.StrokeOpacity {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if taskshape.StrokeDashArray != taskshapeOther.StrokeDashArray {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if taskshape.RX != taskshapeOther.RX {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "RX"))
	}
	if taskshape.FontSize != taskshapeOther.FontSize {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "FontSize"))
	}
	if taskshape.FontWeight != taskshapeOther.FontWeight {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "FontWeight"))
	}
	if taskshape.FontColor != taskshapeOther.FontColor {
		diffs = append(diffs, taskshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// Diff is the Stage method that returns the sequence of operations to transform oldSlice into newSlice.
func (stage *Stage) Diff(
	a GongstructIF,
	fieldName string,
	lenOld, lenNew int,
	equal func(i, j int) bool,
	getNewIdentifier func(j int) string,
) (ops string) {
	m, n := lenOld, lenNew

	// 1. Build the LCS (Longest Common Subsequence) Matrix
	// This helps us find the "anchor" elements that shouldn't move.
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := range m {
		for j := range n {
			if equal(i, j) {
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				// Take the maximum of previous options
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}

	// 2. Backtrack to find which indices in oldSlice are part of the LCS
	// We use a map for O(1) lookups.
	keptIndices := make(map[int]bool)
	i, j := m, n
	for i > 0 && j > 0 {
		if equal(i-1, j-1) {
			keptIndices[i-1] = true
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// 3. PHASE 1: Generate Deletions
	// MUST go from High Index -> Low Index to preserve validity of lower indices.
	for k := m - 1; k >= 0; k-- {
		if !keptIndices[k] {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Delete( %s.%s, %d, %d)", a.GongGetReferenceIdentifier(stage), fieldName, a.GongGetReferenceIdentifier(stage), fieldName, k, k+1)
		}
	}

	// 4. PHASE 2: Generate Insertions
	// We simulate the state of the slice after deletions to determine insertion points.
	// The 'current' slice essentially consists of only the kept LCS items.

	// Track kept indices in old slice
	keptOldIndices := make([]int, 0, len(keptIndices))
	for k := range m {
		if keptIndices[k] {
			keptOldIndices = append(keptOldIndices, k)
		}
	}

	lcsIdx := 0
	// Iterate through the NEW slice. If it matches the current LCS head, we keep it.
	// If it doesn't match, it must be inserted here.
	for k := range n {
		if lcsIdx < len(keptOldIndices) && equal(keptOldIndices[lcsIdx], k) {
			lcsIdx++
		} else {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Insert( %s.%s, %d, %s)", a.GongGetIdentifier(stage), fieldName, a.GongGetIdentifier(stage), fieldName, k, getNewIdentifier(k))
		}
	}

	return ops
}

func __gong__copyBranchCheck[T any](mapOrigCopy map[any]any, from *T) (*T, bool) {
	if to, ok := mapOrigCopy[from]; ok {
		return to.(*T), true
	}
	to := new(T)
	mapOrigCopy[from] = to
	return to, false
}

func __gong__reconstructPointer[T comparable](field *T, refMap map[T]T, instanceField T) {
	var zero T
	if instanceField != zero {
		*field = refMap[instanceField]
	}
}

func __gong__reconstructPointerFromInstance[T comparable](field *T, instMap map[T]T) {
	ref := *field
	var zero T
	if ref != zero {
		*field = zero
		if inst, ok := instMap[ref]; ok {
			*field = inst
		}
	}
}

func __gong__reconstructSliceOfPointersFromReferences[T comparable](field *[]T, refMap map[T]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, b := range instanceSlice {
		*field = append(*field, refMap[b])
	}
}

func __gong__reconstructSliceOfPointersFromInstances[T comparable](field *[]T, instMap map[T]T) {
	var res []T
	for _, ref := range *field {
		if inst, ok := instMap[ref]; ok {
			res = append(res, inst)
		}
	}
	*field = res
}

func __gong__diffSliceOfPointers[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	if slices.Equal(oldSlice, newSlice) {
		return ""
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldSlice),
		len(newSlice),
		func(i, j int) bool {
			return oldSlice[i] == newSlice[j]
		},
		func(j int) string {
			return newSlice[j].GongGetIdentifier(stage)
		},
	)
}

func (stage *Stage) __gong__lookupReference(v any) any {
	switch inst := v.(type) { // insertion point for reference lookup
	case *AllocatedProcessShape:
		if inst != nil {
			return stage.AllocatedProcessShapes_reference[inst]
		}
	case *AllocatedResourceShape:
		if inst != nil {
			return stage.AllocatedResourceShapes_reference[inst]
		}
	case *ControlFlow:
		if inst != nil {
			return stage.ControlFlows_reference[inst]
		}
	case *ControlFlowShape:
		if inst != nil {
			return stage.ControlFlowShapes_reference[inst]
		}
	case *Data:
		if inst != nil {
			return stage.Datas_reference[inst]
		}
	case *DataFlow:
		if inst != nil {
			return stage.DataFlows_reference[inst]
		}
	case *DataFlowShape:
		if inst != nil {
			return stage.DataFlowShapes_reference[inst]
		}
	case *DataShape:
		if inst != nil {
			return stage.DataShapes_reference[inst]
		}
	case *DataStore:
		if inst != nil {
			return stage.DataStores_reference[inst]
		}
	case *DataStoreShape:
		if inst != nil {
			return stage.DataStoreShapes_reference[inst]
		}
	case *DiagramProcess:
		if inst != nil {
			return stage.DiagramProcesss_reference[inst]
		}
	case *ExternalParticipant:
		if inst != nil {
			return stage.ExternalParticipants_reference[inst]
		}
	case *ExternalParticipantShape:
		if inst != nil {
			return stage.ExternalParticipantShapes_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	case *Note:
		if inst != nil {
			return stage.Notes_reference[inst]
		}
	case *NoteControlFlowShape:
		if inst != nil {
			return stage.NoteControlFlowShapes_reference[inst]
		}
	case *NoteDataFlowShape:
		if inst != nil {
			return stage.NoteDataFlowShapes_reference[inst]
		}
	case *NoteShape:
		if inst != nil {
			return stage.NoteShapes_reference[inst]
		}
	case *NoteTaskShape:
		if inst != nil {
			return stage.NoteTaskShapes_reference[inst]
		}
	case *Participant:
		if inst != nil {
			return stage.Participants_reference[inst]
		}
	case *ParticipantShape:
		if inst != nil {
			return stage.ParticipantShapes_reference[inst]
		}
	case *Process:
		if inst != nil {
			return stage.Processs_reference[inst]
		}
	case *ProcessShape:
		if inst != nil {
			return stage.ProcessShapes_reference[inst]
		}
	case *Resource:
		if inst != nil {
			return stage.Resources_reference[inst]
		}
	case *Task:
		if inst != nil {
			return stage.Tasks_reference[inst]
		}
	case *TaskShape:
		if inst != nil {
			return stage.TaskShapes_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *AllocatedProcessShape:
		if ref != nil {
			if inst, ok := stage.AllocatedProcessShapes_instance[ref]; ok {
				return inst
			}
		}
	case *AllocatedResourceShape:
		if ref != nil {
			if inst, ok := stage.AllocatedResourceShapes_instance[ref]; ok {
				return inst
			}
		}
	case *ControlFlow:
		if ref != nil {
			if inst, ok := stage.ControlFlows_instance[ref]; ok {
				return inst
			}
		}
	case *ControlFlowShape:
		if ref != nil {
			if inst, ok := stage.ControlFlowShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Data:
		if ref != nil {
			if inst, ok := stage.Datas_instance[ref]; ok {
				return inst
			}
		}
	case *DataFlow:
		if ref != nil {
			if inst, ok := stage.DataFlows_instance[ref]; ok {
				return inst
			}
		}
	case *DataFlowShape:
		if ref != nil {
			if inst, ok := stage.DataFlowShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DataShape:
		if ref != nil {
			if inst, ok := stage.DataShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DataStore:
		if ref != nil {
			if inst, ok := stage.DataStores_instance[ref]; ok {
				return inst
			}
		}
	case *DataStoreShape:
		if ref != nil {
			if inst, ok := stage.DataStoreShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramProcess:
		if ref != nil {
			if inst, ok := stage.DiagramProcesss_instance[ref]; ok {
				return inst
			}
		}
	case *ExternalParticipant:
		if ref != nil {
			if inst, ok := stage.ExternalParticipants_instance[ref]; ok {
				return inst
			}
		}
	case *ExternalParticipantShape:
		if ref != nil {
			if inst, ok := stage.ExternalParticipantShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	case *Note:
		if ref != nil {
			if inst, ok := stage.Notes_instance[ref]; ok {
				return inst
			}
		}
	case *NoteControlFlowShape:
		if ref != nil {
			if inst, ok := stage.NoteControlFlowShapes_instance[ref]; ok {
				return inst
			}
		}
	case *NoteDataFlowShape:
		if ref != nil {
			if inst, ok := stage.NoteDataFlowShapes_instance[ref]; ok {
				return inst
			}
		}
	case *NoteShape:
		if ref != nil {
			if inst, ok := stage.NoteShapes_instance[ref]; ok {
				return inst
			}
		}
	case *NoteTaskShape:
		if ref != nil {
			if inst, ok := stage.NoteTaskShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Participant:
		if ref != nil {
			if inst, ok := stage.Participants_instance[ref]; ok {
				return inst
			}
		}
	case *ParticipantShape:
		if ref != nil {
			if inst, ok := stage.ParticipantShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Process:
		if ref != nil {
			if inst, ok := stage.Processs_instance[ref]; ok {
				return inst
			}
		}
	case *ProcessShape:
		if ref != nil {
			if inst, ok := stage.ProcessShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Resource:
		if ref != nil {
			if inst, ok := stage.Resources_instance[ref]; ok {
				return inst
			}
		}
	case *Task:
		if ref != nil {
			if inst, ok := stage.Tasks_instance[ref]; ok {
				return inst
			}
		}
	case *TaskShape:
		if ref != nil {
			if inst, ok := stage.TaskShapes_instance[ref]; ok {
				return inst
			}
		}
	default:
		_ = ref
	}
	return nil
}

func __gong__reconstructInterfaceFromReferences[T any](stage *Stage, field *T, instanceField T) {
	if r := stage.__gong__lookupReference(instanceField); r != nil {
		if typed, ok := r.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructInterfaceFromInstances[T any](stage *Stage, field *T) {
	if inst := stage.__gong__lookupInstance(*field); inst != nil {
		if typed, ok := inst.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructSliceOfInterfacesFromReferences[T any](stage *Stage, field *[]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, elem := range instanceSlice {
		if r := stage.__gong__lookupReference(elem); r != nil {
			if typed, ok := r.(T); ok {
				*field = append(*field, typed)
			}
		}
	}
}

func __gong__reconstructSliceOfInterfacesFromInstances[T any](stage *Stage, field *[]T) {
	var res []T
	for _, ref := range *field {
		if inst := stage.__gong__lookupInstance(ref); inst != nil {
			if typed, ok := inst.(T); ok {
				res = append(res, typed)
			}
		}
	}
	*field = res
}

func __gong__diffSliceOfInterfaces[T any](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	var oldInsts, newInsts []GongstructIF
	for _, e := range oldSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			oldInsts = append(oldInsts, inst)
		}
	}
	for _, e := range newSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			newInsts = append(newInsts, inst)
		}
	}
	if len(oldInsts) == len(newInsts) {
		same := true
		for i := range oldInsts {
			if any(oldInsts[i]) != any(newInsts[i]) {
				same = false
				break
			}
		}
		if same {
			return ""
		}
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldInsts),
		len(newInsts),
		func(i, j int) bool {
			return any(oldInsts[i]) == any(newInsts[j])
		},
		func(j int) string {
			return newInsts[j].GongGetIdentifier(stage)
		},
	)
}

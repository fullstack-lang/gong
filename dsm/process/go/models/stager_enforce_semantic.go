package models

import (
	"fmt"
	"log"
	"time"
)

func (stager *Stager) enforceSemantic() (needCommit bool) {
	stage := stager.stage
	needCommit = stager.enforceThereIsARootLibrary() || needCommit

	// computes fields that are not persisted
	stager.enforceOwningLibraryAndObjects()
	stager.computeDataFields()
	stager.computeResourceFields()
	stager.enforceStagerMaps()
	stager.computeTaskFields()
	stager.computeParticipantFields()
	stager.computeDataStoreFields()
	stager.computeDataFlowShapeFields()

	pass := 0
	for {
		if pass > 10 {
			log.Println("enforceSemantic reached 10 passes. Breaking loop.")
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), "Semantic enforcement reached maximum number of passes (10). Breaking loop.")
			}
			break
		}
		if stager.enforceSemanticOnePass(false, stage) {
			needCommit = true
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprint("Stage was modified to enforce semantic, pass ", pass))
			}
			pass++
		} else {
			break
		}
	}

	// computes fields that are not persisted
	stager.enforceOwningLibraryAndObjects()
	stager.computeDataFields()
	stager.computeResourceFields()
	stager.enforceStagerMaps()
	stager.computeTaskFields()
	stager.computeParticipantFields()
	stager.computeDataStoreFields()
	stager.computeDataFlowShapeFields()

	if needCommit {
		if stager.probeForm != nil {
			stager.probeForm.CommitNotificationTable()
		}
		stage.CommitWithSuspendedCallbacks()
	}

	return
}

func (stager *Stager) enforceSemanticOnePass(needCommit bool, stage *Stage) bool {
	methods := []struct {
		name string
		fn   func() bool
	}{
		// abstract semantic check
		{"Assign Probe Callback", stager.assignProbeCallback},

		// VERY important because the probe only unstages objects
		// this is the Clean that delete them from slices and pointers that reference
		// them. If the checkout is not performed, the stage might be dirty
		// with slices of pointer or pointer to unstaged instance
		{"Clean stage", func() bool { return stage.Clean() }},
		{"Enforce default values", stager.enforceDefaultValues},
		{"Enforce data semantic rules", stager.enforceDataSemanticRules},
		{"Enforce resource semantic rules", stager.enforceResourceSemanticRules},
		{"Enforce data store semantic rules", stager.enforceDataStoreSemanticRules},
		{"Enforce orphans abstract element", stager.enforceOrphansAbstractElement},
		{"Enforce task participant consistency", stager.enforceTaskParticipantConsistency},
		{"Enforce task semantic rules", stager.enforceTaskSemanticRules},
		{"Enforce participant semantic rules", stager.enforceParticipantSemanticRules},
		{"Enforce control flow semantic rules", stager.enforceControlFlowRules},
		{"Enforce data flow semantic rules", stager.enforceDataFlowRules},

		// concrete semantic check
		{"Enforce at least one diagram per process", stager.enforceAtLeastOneDiagramPerProcess},
		{"Enforce a process diagram has its owning process", stager.enforceAProcessDiagramHasItsOwningProcess},
		{"Enforce shapes abstract consistency", stager.enforceShapesAbstractConsistency},
		{"Enforce node shape duplicates", stager.enforceNodeShapeDuplicates},
		{"Enforce relation duplicates", stager.enforceRelationDuplicates},
		{"Enforce shape orphans", stager.enforceShapeOrphans},
		{"Enforce control flow shapes rules", stager.enforceControlFlowShapesRules},
		{"Enforce data store shapes rules", stager.enforceDataStoreShapesRules},
		{"Enforce data flow shapes rules", stager.enforceDataFlowShapesRules},
		{"Enforce note shapes rules", stager.enforceNoteShapesRules},
		{"Enforce allocated shapes rules", stager.enforceAllocatedShapesRules},
		{"Enforce participant shape semantic", stager.enforceParticipantShapeSemantic},
		{"Enforce task shape within participant", stager.enforceTaskShapeWithinParticipant},
		{"Enforce diagram size", stager.enforceDiagramSize},
	}

	for _, method := range methods {
		modified := method.fn()
		if modified {
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Semantic check '%s' generated a stage modification", method.name))
			}
			needCommit = true
		}
	}

	return needCommit
}

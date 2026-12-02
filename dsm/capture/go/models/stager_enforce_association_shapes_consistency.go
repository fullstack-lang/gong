package models

import (
	"fmt"
	"time"
)

// enforceAssociationShapeConsistency check that all associations shapes, like TaskOutputShape
// are matched with a an abstract relation (Task-->Deliverable)
func (stager *Stager) enforceAssociationShapeConsistency() bool {
	var needCommit bool
	stage := stager.stage

	validTaskInputs := make(map[concernDeliverableKey]bool)
	validTaskOutputs := make(map[concernDeliverableKey]bool)
	for _, task := range stage.GetInstancesSorted[*Concern]() {
		for _, prod := range task.Inputs {
			validTaskInputs[concernDeliverableKey{Concern: task, Deliverable: prod}] = true
		}
		for _, prod := range task.Outputs {
			validTaskOutputs[concernDeliverableKey{Concern: task, Deliverable: prod}] = true
		}
	}

	validDeliverableViews := make(map[deliverableViewKey]bool)
	validDeliverableConcepts := make(map[deliverableConceptKey]bool)
	for _, deliverable := range stage.GetInstancesSorted[*Deliverable]() {
		for _, view := range deliverable.Views {
			validDeliverableViews[deliverableViewKey{Deliverable: deliverable, View: view}] = true
		}
		for _, concept := range deliverable.Concepts {
			validDeliverableConcepts[deliverableConceptKey{Deliverable: deliverable, Concept: concept}] = true
		}
	}

	validViewConcepts := make(map[viewConceptKey]bool)
	for _, view := range stage.GetInstancesSorted[*View]() {
		for _, concept := range view.Concepts {
			validViewConcepts[viewConceptKey{View: view, Concept: concept}] = true
		}
	}

	validRequirementConcerns := make(map[requirementConcernKey]bool)
	validRequirementViews := make(map[requirementViewKey]bool)
	validRequirementConcepts := make(map[requirementConceptKey]bool)
	for _, req := range stage.GetInstancesSorted[*Requirement]() {
		for _, concern := range req.Concerns {
			validRequirementConcerns[requirementConcernKey{Requirement: req, Concern: concern}] = true
		}
		for _, view := range req.Views {
			validRequirementViews[requirementViewKey{Requirement: req, View: view}] = true
		}
		for _, concept := range req.Concepts {
			validRequirementConcepts[requirementConceptKey{Requirement: req, Concept: concept}] = true
		}
	}

	validNoteDeliverables := make(map[noteDeliverableKey]bool)
	validNoteTasks := make(map[noteTaskKey]bool)
	validNoteResources := make(map[noteResourceKey]bool)
	validNoteViews := make(map[noteViewKey]bool)
	validNoteConcepts := make(map[noteConceptKey]bool)
	for _, note := range stage.GetInstancesSorted[*Note]() {
		for _, prod := range note.Deliverables {
			validNoteDeliverables[noteDeliverableKey{Note: note, Deliverable: prod}] = true
		}
		for _, task := range note.Tasks {
			validNoteTasks[noteTaskKey{Note: note, Task: task}] = true
		}
		for _, res := range note.Resources {
			validNoteResources[noteResourceKey{Note: note, Stakeholder: res}] = true
		}
		for _, view := range note.Views {
			validNoteViews[noteViewKey{Note: note, View: view}] = true
		}
		for _, concept := range note.Concepts {
			validNoteConcepts[noteConceptKey{Note: note, Concept: concept}] = true
		}
	}

	validResourceTasks := make(map[stakeholderConcernKey]bool)
	for _, res := range stage.GetInstancesSorted[*Stakeholder]() {
		for _, task := range res.Concerns {
			validResourceTasks[stakeholderConcernKey{Stakeholder: res, Concern: task}] = true
		}
	}

	for _, shape := range stage.GetInstancesSorted[*ConcernInputShape]() {
		if shape.Concern != nil && shape.Deliverable != nil {
			if !validTaskInputs[concernDeliverableKey{Concern: shape.Concern, Deliverable: shape.Deliverable}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid TaskInputShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*ConcernOutputShape]() {
		if shape.Concern != nil && shape.Deliverable != nil {
			if !validTaskOutputs[concernDeliverableKey{Concern: shape.Concern, Deliverable: shape.Deliverable}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid TaskOutputShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*NoteDeliverableShape]() {
		if shape.Note != nil && shape.Deliverable != nil {
			if !validNoteDeliverables[noteDeliverableKey{Note: shape.Note, Deliverable: shape.Deliverable}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid NoteDeliverableShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*NoteTaskShape]() {
		if shape.Note != nil && shape.Task != nil {
			if !validNoteTasks[noteTaskKey{Note: shape.Note, Task: shape.Task}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid NoteTaskShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*NoteStakeholderShape]() {
		if shape.Note != nil && shape.Stakeholder != nil {
			if !validNoteResources[noteResourceKey{Note: shape.Note, Stakeholder: shape.Stakeholder}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid NoteResourceShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*NoteViewShape]() {
		if shape.Note != nil && shape.View != nil {
			if !validNoteViews[noteViewKey{Note: shape.Note, View: shape.View}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid NoteViewShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*NoteConceptShape]() {
		if shape.Note != nil && shape.Concept != nil {
			if !validNoteConcepts[noteConceptKey{Note: shape.Note, Concept: shape.Concept}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid NoteConceptShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*StakeholderConcernShape]() {
		if shape.Stakeholder != nil && shape.Concern != nil {
			if !validResourceTasks[stakeholderConcernKey{Stakeholder: shape.Stakeholder, Concern: shape.Concern}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid ResourceTaskShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*DeliverableViewShape]() {
		if shape.Deliverable != nil && shape.View != nil {
			if !validDeliverableViews[deliverableViewKey{Deliverable: shape.Deliverable, View: shape.View}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid DeliverableViewShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*ViewConceptShape]() {
		if shape.View != nil && shape.Concept != nil {
			if !validViewConcepts[viewConceptKey{View: shape.View, Concept: shape.Concept}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid ViewConceptShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*RequirementConcernShape]() {
		if shape.Requirement != nil && shape.Concern != nil {
			if !validRequirementConcerns[requirementConcernKey{Requirement: shape.Requirement, Concern: shape.Concern}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid RequirementConcernShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*RequirementViewShape]() {
		if shape.Requirement != nil && shape.View != nil {
			if !validRequirementViews[requirementViewKey{Requirement: shape.Requirement, View: shape.View}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid RequirementViewShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*RequirementConceptShape]() {
		if shape.Requirement != nil && shape.Concept != nil {
			if !validRequirementConcepts[requirementConceptKey{Requirement: shape.Requirement, Concept: shape.Concept}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid RequirementConceptShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	for _, shape := range stage.GetInstancesSorted[*DeliverableConceptShape]() {
		if shape.Deliverable != nil && shape.Concept != nil {
			if !validDeliverableConcepts[deliverableConceptKey{Deliverable: shape.Deliverable, Concept: shape.Concept}] {
				shape.UnstageVoid(stage)
				stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Unstaged invalid DeliverableConceptShape %s", shape.GetName()))
				needCommit = true
			}
		}
	}

	return needCommit
}

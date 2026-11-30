// generated code - do not edit
package models

// AfterCreateFromFront is the Stage method called after a create from front.
func (stage *Stage) AfterCreateFromFront(instance GongstructIF) {
	if instance != nil {
		instance.GongAfterCreateFromFront(stage)
	}
}

type Gong__MouseEvent struct {
	ShiftKey bool
}

// OnAfterUpdateFromFront is the Stage method called after an update from front.
func (stage *Stage) OnAfterUpdateFromFront(old, new GongstructIF) {
	if old != nil {
		old.GongOnAfterUpdateFromFront(stage, new)
	}
}

// AfterDeleteFromFront is the Stage method called after a delete from front.
func (stage *Stage) AfterDeleteFromFront(staged, front GongstructIF) {
	if staged != nil {
		staged.GongAfterDeleteFromFront(stage, front)
	}
}

// insertion point
func (architecturalallocation *ArchitecturalAllocation) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterArchitecturalAllocationCreateCallback != nil {
		stage.OnAfterArchitecturalAllocationCreateCallback.OnAfterCreate(stage, architecturalallocation)
	}
}

func (architecturalallocation *ArchitecturalAllocation) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterArchitecturalAllocationUpdateCallback != nil {
		var frontArchitecturalAllocation *ArchitecturalAllocation
		if front != nil {
			frontArchitecturalAllocation, _ = front.(*ArchitecturalAllocation)
		}
		stage.OnAfterArchitecturalAllocationUpdateCallback.OnAfterUpdate(stage, architecturalallocation, frontArchitecturalAllocation)
	}
}

func (architecturalallocation *ArchitecturalAllocation) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterArchitecturalAllocationDeleteCallback != nil {
		var frontArchitecturalAllocation *ArchitecturalAllocation
		if front != nil {
			frontArchitecturalAllocation, _ = front.(*ArchitecturalAllocation)
		}
		stage.OnAfterArchitecturalAllocationDeleteCallback.OnAfterDelete(stage, architecturalallocation, frontArchitecturalAllocation)
	}
}

func (verificationcase *VerificationCase) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterVerificationCaseCreateCallback != nil {
		stage.OnAfterVerificationCaseCreateCallback.OnAfterCreate(stage, verificationcase)
	}
}

func (verificationcase *VerificationCase) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterVerificationCaseUpdateCallback != nil {
		var frontVerificationCase *VerificationCase
		if front != nil {
			frontVerificationCase, _ = front.(*VerificationCase)
		}
		stage.OnAfterVerificationCaseUpdateCallback.OnAfterUpdate(stage, verificationcase, frontVerificationCase)
	}
}

func (verificationcase *VerificationCase) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterVerificationCaseDeleteCallback != nil {
		var frontVerificationCase *VerificationCase
		if front != nil {
			frontVerificationCase, _ = front.(*VerificationCase)
		}
		stage.OnAfterVerificationCaseDeleteCallback.OnAfterDelete(stage, verificationcase, frontVerificationCase)
	}
}


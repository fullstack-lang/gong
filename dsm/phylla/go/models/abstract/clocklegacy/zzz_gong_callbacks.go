// generated code - do not edit
package clocklegacy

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
func (clocklegacyabstract *ClockLegacyAbstract) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterClockLegacyAbstractCreateCallback != nil {
		stage.OnAfterClockLegacyAbstractCreateCallback.OnAfterCreate(stage, clocklegacyabstract)
	}
}

func (clocklegacyabstract *ClockLegacyAbstract) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterClockLegacyAbstractUpdateCallback != nil {
		var frontClockLegacyAbstract *ClockLegacyAbstract
		if front != nil {
			frontClockLegacyAbstract, _ = front.(*ClockLegacyAbstract)
		}
		stage.OnAfterClockLegacyAbstractUpdateCallback.OnAfterUpdate(stage, clocklegacyabstract, frontClockLegacyAbstract)
	}
}

func (clocklegacyabstract *ClockLegacyAbstract) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterClockLegacyAbstractDeleteCallback != nil {
		var frontClockLegacyAbstract *ClockLegacyAbstract
		if front != nil {
			frontClockLegacyAbstract, _ = front.(*ClockLegacyAbstract)
		}
		stage.OnAfterClockLegacyAbstractDeleteCallback.OnAfterDelete(stage, clocklegacyabstract, frontClockLegacyAbstract)
	}
}


// generated code - do not edit
package sofa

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
func (sofaabstract *SofaAbstract) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterSofaAbstractCreateCallback != nil {
		stage.OnAfterSofaAbstractCreateCallback.OnAfterCreate(stage, sofaabstract)
	}
}

func (sofaabstract *SofaAbstract) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSofaAbstractUpdateCallback != nil {
		var frontSofaAbstract *SofaAbstract
		if front != nil {
			frontSofaAbstract, _ = front.(*SofaAbstract)
		}
		stage.OnAfterSofaAbstractUpdateCallback.OnAfterUpdate(stage, sofaabstract, frontSofaAbstract)
	}
}

func (sofaabstract *SofaAbstract) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterSofaAbstractDeleteCallback != nil {
		var frontSofaAbstract *SofaAbstract
		if front != nil {
			frontSofaAbstract, _ = front.(*SofaAbstract)
		}
		stage.OnAfterSofaAbstractDeleteCallback.OnAfterDelete(stage, sofaabstract, frontSofaAbstract)
	}
}


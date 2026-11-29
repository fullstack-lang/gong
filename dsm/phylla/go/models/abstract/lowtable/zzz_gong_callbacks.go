// generated code - do not edit
package lowtable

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
func (tableabstract *TableAbstract) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterTableAbstractCreateCallback != nil {
		stage.OnAfterTableAbstractCreateCallback.OnAfterCreate(stage, tableabstract)
	}
}

func (tableabstract *TableAbstract) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterTableAbstractUpdateCallback != nil {
		var frontTableAbstract *TableAbstract
		if front != nil {
			frontTableAbstract, _ = front.(*TableAbstract)
		}
		stage.OnAfterTableAbstractUpdateCallback.OnAfterUpdate(stage, tableabstract, frontTableAbstract)
	}
}

func (tableabstract *TableAbstract) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterTableAbstractDeleteCallback != nil {
		var frontTableAbstract *TableAbstract
		if front != nil {
			frontTableAbstract, _ = front.(*TableAbstract)
		}
		stage.OnAfterTableAbstractDeleteCallback.OnAfterDelete(stage, tableabstract, frontTableAbstract)
	}
}


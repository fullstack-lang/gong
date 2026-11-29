// generated code - do not edit
package mirror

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
func (mirrorabstract *MirrorAbstract) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterMirrorAbstractCreateCallback != nil {
		stage.OnAfterMirrorAbstractCreateCallback.OnAfterCreate(stage, mirrorabstract)
	}
}

func (mirrorabstract *MirrorAbstract) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterMirrorAbstractUpdateCallback != nil {
		var frontMirrorAbstract *MirrorAbstract
		if front != nil {
			frontMirrorAbstract, _ = front.(*MirrorAbstract)
		}
		stage.OnAfterMirrorAbstractUpdateCallback.OnAfterUpdate(stage, mirrorabstract, frontMirrorAbstract)
	}
}

func (mirrorabstract *MirrorAbstract) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterMirrorAbstractDeleteCallback != nil {
		var frontMirrorAbstract *MirrorAbstract
		if front != nil {
			frontMirrorAbstract, _ = front.(*MirrorAbstract)
		}
		stage.OnAfterMirrorAbstractDeleteCallback.OnAfterDelete(stage, mirrorabstract, frontMirrorAbstract)
	}
}


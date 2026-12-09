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
func (commitentry *CommitEntry) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterCommitEntryCreateCallback != nil {
		stage.OnAfterCommitEntryCreateCallback.OnAfterCreate(stage, commitentry)
	}
}

func (commitentry *CommitEntry) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCommitEntryUpdateCallback != nil {
		var frontCommitEntry *CommitEntry
		if front != nil {
			frontCommitEntry, _ = front.(*CommitEntry)
		}
		stage.OnAfterCommitEntryUpdateCallback.OnAfterUpdate(stage, commitentry, frontCommitEntry)
	}
}

func (commitentry *CommitEntry) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterCommitEntryDeleteCallback != nil {
		var frontCommitEntry *CommitEntry
		if front != nil {
			frontCommitEntry, _ = front.(*CommitEntry)
		}
		stage.OnAfterCommitEntryDeleteCallback.OnAfterDelete(stage, commitentry, frontCommitEntry)
	}
}

func (filestatus *FileStatus) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterFileStatusCreateCallback != nil {
		stage.OnAfterFileStatusCreateCallback.OnAfterCreate(stage, filestatus)
	}
}

func (filestatus *FileStatus) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterFileStatusUpdateCallback != nil {
		var frontFileStatus *FileStatus
		if front != nil {
			frontFileStatus, _ = front.(*FileStatus)
		}
		stage.OnAfterFileStatusUpdateCallback.OnAfterUpdate(stage, filestatus, frontFileStatus)
	}
}

func (filestatus *FileStatus) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterFileStatusDeleteCallback != nil {
		var frontFileStatus *FileStatus
		if front != nil {
			frontFileStatus, _ = front.(*FileStatus)
		}
		stage.OnAfterFileStatusDeleteCallback.OnAfterDelete(stage, filestatus, frontFileStatus)
	}
}

func (repository *Repository) GongAfterCreateFromFront(stage *Stage) {
	if stage.OnAfterRepositoryCreateCallback != nil {
		stage.OnAfterRepositoryCreateCallback.OnAfterCreate(stage, repository)
	}
}

func (repository *Repository) GongOnAfterUpdateFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterRepositoryUpdateCallback != nil {
		var frontRepository *Repository
		if front != nil {
			frontRepository, _ = front.(*Repository)
		}
		stage.OnAfterRepositoryUpdateCallback.OnAfterUpdate(stage, repository, frontRepository)
	}
}

func (repository *Repository) GongAfterDeleteFromFront(stage *Stage, front GongstructIF) {
	if stage.OnAfterRepositoryDeleteCallback != nil {
		var frontRepository *Repository
		if front != nil {
			frontRepository, _ = front.(*Repository)
		}
		stage.OnAfterRepositoryDeleteCallback.OnAfterDelete(stage, repository, frontRepository)
	}
}


// generated code - do not edit
package models

// insertion point
func (inst *CommitEntry) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Repository":
		switch reverseField.Fieldname {
		case "Commits":
			if _repository, ok := stage.Repository_Commits_reverseMap[inst]; ok {
				res = _repository.Name
			}
		}
	}
	return
}

func (inst *FileStatus) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Repository":
		switch reverseField.Fieldname {
		case "StagedFiles":
			if _repository, ok := stage.Repository_StagedFiles_reverseMap[inst]; ok {
				res = _repository.Name
			}
		case "UnstagedFiles":
			if _repository, ok := stage.Repository_UnstagedFiles_reverseMap[inst]; ok {
				res = _repository.Name
			}
		}
	}
	return
}

func (inst *Repository) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {
	res = ""
	return
}

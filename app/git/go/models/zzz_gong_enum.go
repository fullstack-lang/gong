// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for FileAreaEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (fileareaenum FileAreaEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch fileareaenum {
	// insertion code per enum code
	case FileAreaStaged:
		res = "STAGED"
	case FileAreaUnstaged:
		res = "UNSTAGED"
	}
	return
}

func (fileareaenum *FileAreaEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "STAGED":
		*fileareaenum = FileAreaStaged
		return
	case "UNSTAGED":
		*fileareaenum = FileAreaUnstaged
		return
	default:
		return errUnkownEnum
	}
}

func (fileareaenum *FileAreaEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "FileAreaStaged":
		*fileareaenum = FileAreaStaged
	case "FileAreaUnstaged":
		*fileareaenum = FileAreaUnstaged
	default:
		err = errUnkownEnum
	}
	return
}

func (fileareaenum *FileAreaEnum) ToCodeString() (res string) {

	switch *fileareaenum {
	// insertion code per enum code
	case FileAreaStaged:
		res = "FileAreaStaged"
	case FileAreaUnstaged:
		res = "FileAreaUnstaged"
	}
	return
}

func (fileareaenum FileAreaEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "FileAreaStaged")
	res = append(res, "FileAreaUnstaged")

	return
}

func (fileareaenum FileAreaEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "STAGED")
	res = append(res, "UNSTAGED")

	return
}

// Utility function for RepoStateEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (repostateenum RepoStateEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch repostateenum {
	// insertion code per enum code
	case RepoStateNoDirectory:
		res = "NO_DIRECTORY"
	case RepoStateUninitialized:
		res = "UNINITIALIZED"
	case RepoStateReady:
		res = "READY"
	}
	return
}

func (repostateenum *RepoStateEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "NO_DIRECTORY":
		*repostateenum = RepoStateNoDirectory
		return
	case "UNINITIALIZED":
		*repostateenum = RepoStateUninitialized
		return
	case "READY":
		*repostateenum = RepoStateReady
		return
	default:
		return errUnkownEnum
	}
}

func (repostateenum *RepoStateEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "RepoStateNoDirectory":
		*repostateenum = RepoStateNoDirectory
	case "RepoStateUninitialized":
		*repostateenum = RepoStateUninitialized
	case "RepoStateReady":
		*repostateenum = RepoStateReady
	default:
		err = errUnkownEnum
	}
	return
}

func (repostateenum *RepoStateEnum) ToCodeString() (res string) {

	switch *repostateenum {
	// insertion code per enum code
	case RepoStateNoDirectory:
		res = "RepoStateNoDirectory"
	case RepoStateUninitialized:
		res = "RepoStateUninitialized"
	case RepoStateReady:
		res = "RepoStateReady"
	}
	return
}

func (repostateenum RepoStateEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "RepoStateNoDirectory")
	res = append(res, "RepoStateUninitialized")
	res = append(res, "RepoStateReady")

	return
}

func (repostateenum RepoStateEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "NO_DIRECTORY")
	res = append(res, "UNINITIALIZED")
	res = append(res, "READY")

	return
}

// Utility function for SelectionKindEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (selectionkindenum SelectionKindEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch selectionkindenum {
	// insertion code per enum code
	case SelectionOverview:
		res = "OVERVIEW"
	case SelectionStagedAll:
		res = "STAGED_ALL"
	case SelectionUnstagedAll:
		res = "UNSTAGED_ALL"
	case SelectionFile:
		res = "FILE"
	case SelectionCommit:
		res = "COMMIT"
	}
	return
}

func (selectionkindenum *SelectionKindEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "OVERVIEW":
		*selectionkindenum = SelectionOverview
		return
	case "STAGED_ALL":
		*selectionkindenum = SelectionStagedAll
		return
	case "UNSTAGED_ALL":
		*selectionkindenum = SelectionUnstagedAll
		return
	case "FILE":
		*selectionkindenum = SelectionFile
		return
	case "COMMIT":
		*selectionkindenum = SelectionCommit
		return
	default:
		return errUnkownEnum
	}
}

func (selectionkindenum *SelectionKindEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "SelectionOverview":
		*selectionkindenum = SelectionOverview
	case "SelectionStagedAll":
		*selectionkindenum = SelectionStagedAll
	case "SelectionUnstagedAll":
		*selectionkindenum = SelectionUnstagedAll
	case "SelectionFile":
		*selectionkindenum = SelectionFile
	case "SelectionCommit":
		*selectionkindenum = SelectionCommit
	default:
		err = errUnkownEnum
	}
	return
}

func (selectionkindenum *SelectionKindEnum) ToCodeString() (res string) {

	switch *selectionkindenum {
	// insertion code per enum code
	case SelectionOverview:
		res = "SelectionOverview"
	case SelectionStagedAll:
		res = "SelectionStagedAll"
	case SelectionUnstagedAll:
		res = "SelectionUnstagedAll"
	case SelectionFile:
		res = "SelectionFile"
	case SelectionCommit:
		res = "SelectionCommit"
	}
	return
}

func (selectionkindenum SelectionKindEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "SelectionOverview")
	res = append(res, "SelectionStagedAll")
	res = append(res, "SelectionUnstagedAll")
	res = append(res, "SelectionFile")
	res = append(res, "SelectionCommit")

	return
}

func (selectionkindenum SelectionKindEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "OVERVIEW")
	res = append(res, "STAGED_ALL")
	res = append(res, "UNSTAGED_ALL")
	res = append(res, "FILE")
	res = append(res, "COMMIT")

	return
}

// end of insertion point for enum utility functions

type GongstructEnumStringField interface {
	Codes() []string
	CodeValues() []string
	ToString() string
}

type GongEnumStringPointer interface {
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumStringField = GongEnumStringPointer

type GongstructEnumIntField interface {
	int
	Codes() []string
	CodeValues() []int
}

type GongEnumIntPointer interface {
	//insertion point for pointers to enum int types
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumIntField = GongEnumIntPointer

// Last line of the template

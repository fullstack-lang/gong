// generated code - do not edit
package models

import "time"

// CleanSlice is the Stage method that removes unstaged elements from a slice of pointers.
func (stage *Stage) CleanSlice[T GongstructPtr](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if stage.IsStaged(element) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

// CleanPointer is the Stage method that sets the pointer to nil if the referenced element is not staged.
func (stage *Stage) CleanPointer[T GongstructPtr](element *T) (modified bool) {
	var zero T
	if *element == zero {
		return
	}

	if !stage.IsStaged(*element) {
		*element = zero
		modified = true
		return
	}
	return
}

// CleanInterface is the Stage method that sets the interface field to nil if the referenced element is nil, typed-nil, or not staged.
func (stage *Stage) CleanInterface[T any](element *T) (modified bool) {
	if any(*element) == nil {
		return false
	}
	inst, ok := GongUnwrapInterface(*element)
	if !ok || !stage.IsStaged(inst) {
		var zero T
		*element = zero
		return true
	}
	return false
}

// CleanInterfaceSlice is the Stage method that removes nil, typed-nil, and unstaged elements from a slice of interfaces.
func (stage *Stage) CleanInterfaceSlice[T any](slice *[]T) (modified bool) {
	if *slice == nil {
		return false
	}

	var cleanedSlice []T
	for _, element := range *slice {
		if inst, ok := GongUnwrapInterface(element); ok && stage.IsStaged(inst) {
			cleanedSlice = append(cleanedSlice, element)
		}
	}
	modified = len(cleanedSlice) != len(*slice)
	if modified {
		*slice = cleanedSlice
	}
	return
}

type GongCleaner interface {
	GongClean(stage *Stage) (modified bool)
}

// insertion point per named struct
// Clean garbage collect unstaged instances that are referenced by Astruct
func (astruct *Astruct) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&astruct.Anarrayofb) || modified
	modified = stage.CleanSlice(&astruct.Dstruct4s) || modified
	modified = stage.CleanSlice(&astruct.Anarrayofa) || modified
	modified = stage.CleanSlice(&astruct.Anotherarrayofb) || modified
	modified = stage.CleanSlice(&astruct.AnarrayofbUse) || modified
	modified = stage.CleanSlice(&astruct.Anarrayofb2Use) || modified
	modified = stage.CleanInterfaceSlice(&astruct.AnInterfaceSlice) || modified
	// insertion point per field
	modified = stage.CleanPointer(&astruct.Associationtob) || modified
	modified = stage.CleanPointer(&astruct.Anotherassociationtob_2) || modified
	modified = stage.CleanPointer(&astruct.Bstruct) || modified
	modified = stage.CleanPointer(&astruct.Bstruct2) || modified
	modified = stage.CleanPointer(&astruct.Dstruct) || modified
	modified = stage.CleanPointer(&astruct.Dstruct2) || modified
	modified = stage.CleanPointer(&astruct.Dstruct3) || modified
	modified = stage.CleanPointer(&astruct.Dstruct4) || modified
	modified = stage.CleanPointer(&astruct.AnAstruct) || modified
	modified = stage.CleanInterface(&astruct.AnInterface) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AstructBstruct2Use
func (astructbstruct2use *AstructBstruct2Use) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&astructbstruct2use.Bstrcut2) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by AstructBstructUse
func (astructbstructuse *AstructBstructUse) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&astructbstructuse.Bstruct2) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by Dstruct
func (dstruct *Dstruct) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&dstruct.Anarrayofb) || modified
	modified = stage.CleanSlice(&dstruct.Gstructs) || modified
	// insertion point per field
	modified = stage.CleanPointer(&dstruct.Gstruct) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by staged elements
func (stage *Stage) Clean() (modified bool) {
	return stage.GongCleanOnce(make(map[any]bool))
}

func (stage *Stage) GongCleanOnce(visited map[any]bool) (modified bool) {
	if visited[stage] {
		return false
	}
	visited[stage] = true
	for _, instance := range stage.GetInstances() {
		if cleaner, ok := any(instance).(GongCleaner); ok {
			modified = cleaner.GongClean(stage) || modified
		}
	}
	stage.SyncReverseInterfaces()
	if modified {
		if stage.probeIF != nil {
			stage.probeIF.AddNotification(time.Now(), "Stage clean generated a modification")
		}
	}
	return
}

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
// Clean garbage collect unstaged instances that are referenced by Arrow
func (arrow *Arrow) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&arrow.From) || modified
	modified = stage.CleanPointer(&arrow.To) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by Gantt
func (gantt *Gantt) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&gantt.Lanes) || modified
	modified = stage.CleanSlice(&gantt.Milestones) || modified
	modified = stage.CleanSlice(&gantt.Groups) || modified
	modified = stage.CleanSlice(&gantt.Arrows) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Group
func (group *Group) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&group.GroupLanes) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by Lane
func (lane *Lane) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&lane.Bars) || modified
	// insertion point per field
	return
}

// Clean garbage collect unstaged instances that are referenced by LaneUse
func (laneuse *LaneUse) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	// insertion point per field
	modified = stage.CleanPointer(&laneuse.Lane) || modified
	return
}

// Clean garbage collect unstaged instances that are referenced by Milestone
func (milestone *Milestone) GongClean(stage *Stage) (modified bool) {
	// insertion point per field
	modified = stage.CleanSlice(&milestone.LanesToDisplay) || modified
	// insertion point per field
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

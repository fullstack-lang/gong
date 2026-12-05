package models

import "time"

// enforceDuplicateRemove parses all associations between AbstractType
// and deletes duplicates within these associations
func (stager *Stager) enforceDuplicateRemove() (needCommit bool) {
	stage := stager.stage

	needCommit = removeDuplicatesSlice(stager, &stager.getRootLibrary().SubLibraries) || needCommit

	for diagram := range *stage.GetInstancesSet[*Diagram]() {
		needCommit = removeDuplicatesSlice(stager, &diagram.Product_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.ProductComposition_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.ProductReference_Shapes) || needCommit

		needCommit = removeDuplicatesSlice(stager, &diagram.Task_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.TaskComposition_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.TaskInputShapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.TaskOutputShapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.TaskPredecessorShapes) || needCommit

		needCommit = removeDuplicatesSlice(stager, &diagram.Note_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.NoteProductShapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.NoteTaskShapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.NoteResourceShapes) || needCommit

		needCommit = removeDuplicatesSlice(stager, &diagram.Resource_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.ResourceComposition_Shapes) || needCommit
		needCommit = removeDuplicatesSlice(stager, &diagram.ResourceTaskShapes) || needCommit
	}

	for library := range *stage.GetInstancesSet[*Library]() {
		needCommit = removeDuplicatesSlice(stager, &library.SubLibraries) || needCommit
		needCommit = removeDuplicatesSlice(stager, &library.RootProducts) || needCommit
		needCommit = removeDuplicatesSlice(stager, &library.RootTasks) || needCommit
		needCommit = removeDuplicatesSlice(stager, &library.RootResources) || needCommit
		needCommit = removeDuplicatesSlice(stager, &library.ResourceTasks) || needCommit
		needCommit = removeDuplicatesSlice(stager, &library.Notes) || needCommit
	}

	for product := range *stage.GetInstancesSet[*Product]() {
		needCommit = removeDuplicatesSlice(stager, &product.SubProducts) || needCommit
	}

	for task := range *stage.GetInstancesSet[*Task]() {
		needCommit = removeDuplicatesSlice(stager, &task.SubTasks) || needCommit
		needCommit = removeDuplicatesSlice(stager, &task.Inputs) || needCommit
		needCommit = removeDuplicatesSlice(stager, &task.Outputs) || needCommit
		needCommit = removeDuplicatesSlice(stager, &task.Predecessors) || needCommit
		needCommit = removeDuplicatesSlice(stager, &task.TaskGroups) || needCommit
	}

	for taskGroup := range *stage.GetInstancesSet[*TaskGroup]() {
		needCommit = removeDuplicatesSlice(stager, &taskGroup.Tasks) || needCommit
	}

	for note := range *stage.GetInstancesSet[*Note]() {
		needCommit = removeDuplicatesSlice(stager, &note.Products) || needCommit
		needCommit = removeDuplicatesSlice(stager, &note.Tasks) || needCommit
		needCommit = removeDuplicatesSlice(stager, &note.Resources) || needCommit
	}

	for resource := range *stage.GetInstancesSet[*Resource]() {
		needCommit = removeDuplicatesSlice(stager, &resource.SubResources) || needCommit
	}

	seenResourceTaskPairs := make(map[resourceTaskKey]bool)
	for _, rt := range stage.GetInstancesByOrder[*ResourceTask]() {
		if rt.Resource != nil && rt.Task != nil {
			key := resourceTaskKey{Resource: rt.Resource, Task: rt.Task}
			if seenResourceTaskPairs[key] {
				rt.UnstageVoid(stage)
				if stager.probeForm != nil {
					stager.probeForm.AddNotification(time.Now(), "Removed duplicate ResourceTask: "+rt.GetName())
				}
				needCommit = true
			} else {
				seenResourceTaskPairs[key] = true
			}
		}
	}

	return
}

// removeDuplicatesSlice is a generic helper that removes duplicate pointers from a slice.
// It keeps the first occurrence of each element and preserves order.
// It returns true if any duplicates were removed.
func removeDuplicatesSlice[T PointerToGongstruct](stager *Stager, slicePtr *[]T) bool {
	keys := make(map[T]bool)
	list := []T{}
	changed := false
	for _, entry := range *slicePtr {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		} else {
			changed = true
			if stager.probeForm != nil {
				stager.probeForm.AddNotification(time.Now(), "Removed duplicate entry from slice: "+entry.GetName())
			}
		}
	}
	if changed {
		*slicePtr = list
	}
	return changed
}

// generated code - do not edit
package models

// insertion point
func (inst *DataCorrespondence) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramProcstruct":
		switch reverseField.Fieldname {
		case "DataCorrespondences":
			if _diagramprocstruct, ok := stage.DiagramProcstruct_DataCorrespondences_reverseMap[inst]; ok {
				res = _diagramprocstruct.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "DataCorrespondences":
			if _library, ok := stage.Library_DataCorrespondences_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "DataCorrespondencesWhoseNodeIsExpanded":
			if _library, ok := stage.Library_DataCorrespondencesWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *DataCorrespondenceShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramProcstruct":
		switch reverseField.Fieldname {
		case "DataCorrespondence_Shapes":
			if _diagramprocstruct, ok := stage.DiagramProcstruct_DataCorrespondence_Shapes_reverseMap[inst]; ok {
				res = _diagramprocstruct.Name
			}
		}
	}
	return
}

func (inst *DiagramProcstruct) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "Diagrams":
			if _library, ok := stage.Library_Diagrams_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "DiagramsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_DiagramsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *Library) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Library":
		switch reverseField.Fieldname {
		case "SubLibraries":
			if _library, ok := stage.Library_SubLibraries_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "SubLibrariesWhoseNodeIsExpanded":
			if _library, ok := stage.Library_SubLibrariesWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *ResourceAllocation) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramProcstruct":
		switch reverseField.Fieldname {
		case "ResourceAllocations":
			if _diagramprocstruct, ok := stage.DiagramProcstruct_ResourceAllocations_reverseMap[inst]; ok {
				res = _diagramprocstruct.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "ResourceAllocations":
			if _library, ok := stage.Library_ResourceAllocations_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "ResourceAllocationsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_ResourceAllocationsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *ResourceAllocationShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramProcstruct":
		switch reverseField.Fieldname {
		case "ResourceAllocation_Shapes":
			if _diagramprocstruct, ok := stage.DiagramProcstruct_ResourceAllocation_Shapes_reverseMap[inst]; ok {
				res = _diagramprocstruct.Name
			}
		}
	}
	return
}

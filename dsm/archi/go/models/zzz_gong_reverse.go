// generated code - do not edit
package models

// insertion point
func (inst *DataCorrespondence) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "DataCorrespondences":
			if _diagramarchi, ok := stage.DiagramArchi_DataCorrespondences_reverseMap[inst]; ok {
				res = _diagramarchi.Name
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
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "DataCorrespondence_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_DataCorrespondence_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *DiagramArchi) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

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

func (inst *ProcessDataShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "ProcessData_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_ProcessData_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *ProcessParticipantShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "ProcessParticipant_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_ProcessParticipant_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *ProcessResourceShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "ProcessResource_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_ProcessResource_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *ResourceAllocation) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "ResourceAllocations":
			if _diagramarchi, ok := stage.DiagramArchi_ResourceAllocations_reverseMap[inst]; ok {
				res = _diagramarchi.Name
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
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "ResourceAllocation_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_ResourceAllocation_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *StructureDataShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "StructureData_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_StructureData_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *StructurePartShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "StructurePart_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_StructurePart_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

func (inst *StructureSystemShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramArchi":
		switch reverseField.Fieldname {
		case "StructureSystem_Shapes":
			if _diagramarchi, ok := stage.DiagramArchi_StructureSystem_Shapes_reverseMap[inst]; ok {
				res = _diagramarchi.Name
			}
		}
	}
	return
}

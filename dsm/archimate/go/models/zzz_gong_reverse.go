// generated code - do not edit
package models

// insertion point
func (inst *ArchimateElement) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Diagram":
		switch reverseField.Fieldname {
		case "Elements":
			if _diagram, ok := stage.Diagram_Elements_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		case "ElementsWhoseNodeIsExpanded":
			if _diagram, ok := stage.Diagram_ElementsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	case "Folder":
		switch reverseField.Fieldname {
		case "Elements":
			if _folder, ok := stage.Folder_Elements_reverseMap[inst]; ok {
				res = _folder.Name
			}
		case "ElementsWhoseNodeIsExpanded":
			if _folder, ok := stage.Folder_ElementsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _folder.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "Elements":
			if _library, ok := stage.Library_Elements_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "ElementsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_ElementsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *ConnectionShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Diagram":
		switch reverseField.Fieldname {
		case "Connection_Shapes":
			if _diagram, ok := stage.Diagram_Connection_Shapes_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	}
	return
}

func (inst *ControlPointShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "ConnectionShape":
		switch reverseField.Fieldname {
		case "ControlPointShapes":
			if _connectionshape, ok := stage.ConnectionShape_ControlPointShapes_reverseMap[inst]; ok {
				res = _connectionshape.Name
			}
		}
	}
	return
}

func (inst *Diagram) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Folder":
		switch reverseField.Fieldname {
		case "Diagrams":
			if _folder, ok := stage.Folder_Diagrams_reverseMap[inst]; ok {
				res = _folder.Name
			}
		case "DiagramsWhoseNodeIsExpanded":
			if _folder, ok := stage.Folder_DiagramsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _folder.Name
			}
		}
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

func (inst *DiagramGroupShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Diagram":
		switch reverseField.Fieldname {
		case "Group_Shapes":
			if _diagram, ok := stage.Diagram_Group_Shapes_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	}
	return
}

func (inst *DiagramNoteShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Diagram":
		switch reverseField.Fieldname {
		case "Note_Shapes":
			if _diagram, ok := stage.Diagram_Note_Shapes_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	}
	return
}

func (inst *ElementShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Diagram":
		switch reverseField.Fieldname {
		case "Element_Shapes":
			if _diagram, ok := stage.Diagram_Element_Shapes_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	}
	return
}

func (inst *Folder) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Folder":
		switch reverseField.Fieldname {
		case "SubFolders":
			if _folder, ok := stage.Folder_SubFolders_reverseMap[inst]; ok {
				res = _folder.Name
			}
		case "SubFoldersWhoseNodeIsExpanded":
			if _folder, ok := stage.Folder_SubFoldersWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _folder.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "Folders":
			if _library, ok := stage.Library_Folders_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "FoldersWhoseNodeIsExpanded":
			if _library, ok := stage.Library_FoldersWhoseNodeIsExpanded_reverseMap[inst]; ok {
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

func (inst *Property) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "ArchimateElement":
		switch reverseField.Fieldname {
		case "Properties":
			if _archimateelement, ok := stage.ArchimateElement_Properties_reverseMap[inst]; ok {
				res = _archimateelement.Name
			}
		}
	case "ConnectionShape":
		switch reverseField.Fieldname {
		case "Properties":
			if _connectionshape, ok := stage.ConnectionShape_Properties_reverseMap[inst]; ok {
				res = _connectionshape.Name
			}
		}
	case "Diagram":
		switch reverseField.Fieldname {
		case "Properties":
			if _diagram, ok := stage.Diagram_Properties_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	case "DiagramGroupShape":
		switch reverseField.Fieldname {
		case "Properties":
			if _diagramgroupshape, ok := stage.DiagramGroupShape_Properties_reverseMap[inst]; ok {
				res = _diagramgroupshape.Name
			}
		}
	case "DiagramNoteShape":
		switch reverseField.Fieldname {
		case "Properties":
			if _diagramnoteshape, ok := stage.DiagramNoteShape_Properties_reverseMap[inst]; ok {
				res = _diagramnoteshape.Name
			}
		}
	case "ElementShape":
		switch reverseField.Fieldname {
		case "Properties":
			if _elementshape, ok := stage.ElementShape_Properties_reverseMap[inst]; ok {
				res = _elementshape.Name
			}
		}
	case "Folder":
		switch reverseField.Fieldname {
		case "Properties":
			if _folder, ok := stage.Folder_Properties_reverseMap[inst]; ok {
				res = _folder.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "Properties":
			if _library, ok := stage.Library_Properties_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	case "Relationship":
		switch reverseField.Fieldname {
		case "Properties":
			if _relationship, ok := stage.Relationship_Properties_reverseMap[inst]; ok {
				res = _relationship.Name
			}
		}
	}
	return
}

func (inst *Relationship) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Diagram":
		switch reverseField.Fieldname {
		case "Relationships":
			if _diagram, ok := stage.Diagram_Relationships_reverseMap[inst]; ok {
				res = _diagram.Name
			}
		}
	case "Folder":
		switch reverseField.Fieldname {
		case "Relationships":
			if _folder, ok := stage.Folder_Relationships_reverseMap[inst]; ok {
				res = _folder.Name
			}
		case "RelationshipsWhoseNodeIsExpanded":
			if _folder, ok := stage.Folder_RelationshipsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _folder.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "Relationships":
			if _library, ok := stage.Library_Relationships_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "RelationshipsWhoseNodeIsExpanded":
			if _library, ok := stage.Library_RelationshipsWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

// generated code - do not edit
package models

// insertion point
func (inst *Book) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Books":
			if _diagrambook, ok := stage.DiagramBook_Books_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "Books":
			if _library, ok := stage.Library_Books_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "BooksWhoseNodeIsExpanded":
			if _library, ok := stage.Library_BooksWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	}
	return
}

func (inst *BookShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Book_Shapes":
			if _diagrambook, ok := stage.DiagramBook_Book_Shapes_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	}
	return
}

func (inst *Chapter) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Book":
		switch reverseField.Fieldname {
		case "Chapters":
			if _book, ok := stage.Book_Chapters_reverseMap[inst]; ok {
				res = _book.Name
			}
		case "ChaptersWhoseNodeIsExpanded":
			if _book, ok := stage.Book_ChaptersWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _book.Name
			}
		}
	case "Chapter":
		switch reverseField.Fieldname {
		case "SubChapters":
			if _chapter, ok := stage.Chapter_SubChapters_reverseMap[inst]; ok {
				res = _chapter.Name
			}
		}
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Chapters":
			if _diagrambook, ok := stage.DiagramBook_Chapters_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	}
	return
}

func (inst *ChapterShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Chapter_Shapes":
			if _diagrambook, ok := stage.DiagramBook_Chapter_Shapes_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	}
	return
}

func (inst *DiagramBook) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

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

func (inst *Image) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Chapter":
		switch reverseField.Fieldname {
		case "Images":
			if _chapter, ok := stage.Chapter_Images_reverseMap[inst]; ok {
				res = _chapter.Name
			}
		}
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Images":
			if _diagrambook, ok := stage.DiagramBook_Images_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	case "Library":
		switch reverseField.Fieldname {
		case "Images":
			if _library, ok := stage.Library_Images_reverseMap[inst]; ok {
				res = _library.Name
			}
		case "ImagesWhoseNodeIsExpanded":
			if _library, ok := stage.Library_ImagesWhoseNodeIsExpanded_reverseMap[inst]; ok {
				res = _library.Name
			}
		}
	case "Paragraph":
		switch reverseField.Fieldname {
		case "Images":
			if _paragraph, ok := stage.Paragraph_Images_reverseMap[inst]; ok {
				res = _paragraph.Name
			}
		}
	}
	return
}

func (inst *ImageShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Image_Shapes":
			if _diagrambook, ok := stage.DiagramBook_Image_Shapes_reverseMap[inst]; ok {
				res = _diagrambook.Name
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

func (inst *Paragraph) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "Chapter":
		switch reverseField.Fieldname {
		case "Paragraphs":
			if _chapter, ok := stage.Chapter_Paragraphs_reverseMap[inst]; ok {
				res = _chapter.Name
			}
		}
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Paragraphs":
			if _diagrambook, ok := stage.DiagramBook_Paragraphs_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	}
	return
}

func (inst *ParagraphShape) GongGetReverseFieldOwnerName(stage *Stage, reverseField *GongReverseField) (res string) {

	res = ""
	switch reverseField.GongstructName {
	// insertion point
	case "DiagramBook":
		switch reverseField.Fieldname {
		case "Paragraph_Shapes":
			if _diagrambook, ok := stage.DiagramBook_Paragraph_Shapes_reverseMap[inst]; ok {
				res = _diagrambook.Name
			}
		}
	}
	return
}

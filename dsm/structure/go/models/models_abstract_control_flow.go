package models

type ControlFlow struct {
	//gong:text
	Name string

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	Start *Port

	End *Port
}

var _ AbstractType = (*ControlFlow)(nil)

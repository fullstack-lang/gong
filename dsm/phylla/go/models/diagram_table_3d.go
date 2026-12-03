package models

type Table3DDiagram struct {
	//gong:text
	Name string

	IsHiddenTableInner3DShape bool
	TableInner3DShape         *TableInner3DShape

	IsHiddenTableExtensions3DShape bool
	TableExtensions3DShape         *TableExtensions3DShape

	IsHiddenTableLegs3DShape bool
	TableLegs3DShape         *TableLegs3DShape

	IsHiddenTiledFloor3DShape bool
	TiledFloor3DShape         *TiledFloor3DShape

	Rendered3DShape *Rendered3DShape

	IsChecked bool
	AbstractTypeFields
}

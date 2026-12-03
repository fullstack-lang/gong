package models

type Sofa3DDiagram struct {
	//gong:text
	Name string

	IsHiddenSofaBody3DShape bool
	SofaBody3DShape         *SofaBody3DShape

	IsHiddenSofaSpectatorRays3DShape bool
	SofaSpectatorRays3DShape         *SofaSpectatorRays3DShape

	IsHiddenSofaClassicalWireframe3DShape bool
	SofaClassicalWireframe3DShape         *SofaClassicalWireframe3DShape

	IsHiddenTiledFloor3DShape bool
	TiledFloor3DShape         *TiledFloor3DShape

	Rendered3DShape *Rendered3DShape

	IsChecked bool
	AbstractTypeFields
}

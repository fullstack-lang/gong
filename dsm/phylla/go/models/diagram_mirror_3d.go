package models

type Mirror3DDiagram struct {
	//gong:text
	Name string

	IsHiddenMirrorCore3DShape bool
	MirrorCore3DShape         *MirrorCore3DShape

	IsHiddenMirrorPetals3DShape bool
	MirrorPetals3DShape         *MirrorPetals3DShape

	IsHiddenMirrorSupport3DShape bool
	MirrorSupport3DShape         *MirrorSupport3DShape

	IsHiddenTiledFloor3DShape bool
	TiledFloor3DShape         *TiledFloor3DShape

	Rendered3DShape *Rendered3DShape

	IsChecked bool
	AbstractTypeFields
}

package models

type Clock3DDiagram struct {
	//gong:text
	Name string

	IsHiddenClockOuterDisc3DShape bool
	ClockOuterDisc3DShape         *ClockOuterDisc3DShape

	IsHiddenClockHoursDisc3DShape bool
	ClockHoursDisc3DShape         *ClockHoursDisc3DShape

	IsHiddenClockMinutesDisc3DShape bool
	ClockMinutesDisc3DShape         *ClockMinutesDisc3DShape

	IsHiddenTiledFloor3DShape bool
	TiledFloor3DShape         *TiledFloor3DShape

	Rendered3DShape *Rendered3DShape

	IsChecked bool
	AbstractTypeFields
}

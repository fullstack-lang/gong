package models

type Button struct {
	Name string // used for indentfication of click
	Icon string // material angular icon

	// SVG Icon, overides the angular materal icon
	SVGIcon *SVGIcon

	// Deprecated, uses OnClick instead
	Impl ButtonImplInterface
	// Deprecated, uses OnClick instead
	OnUpdate func(stage *Stage, updatedButton *Button)

	OnClick func() // is called when the button is clicked

	IsDisabled bool

	HasToolTip      bool
	ToolTipText     string
	ToolTipPosition ToolTipPositionEnum

	// ClientOnX and ClientOnY are populated by the frontend when the button is clicked
	ClientOnX float64
	ClientOnY float64

	// SubButtons, when non-empty, renders this button as a cascading submenu in a Menu.
	SubButtons []*Button
}

type ToolTipPositionEnum string

const (
	Below ToolTipPositionEnum = "below"
	Above ToolTipPositionEnum = "above"
	Left  ToolTipPositionEnum = "left"
	Right ToolTipPositionEnum = "right"
)

type ButtonImplInterface interface {
	// ButtonUpdated function is called each time a Button is modified
	ButtonUpdated(tage *Stage, button, updatedButton *Button)
}

func (button *Button) OnAfterUpdate(stage *Stage, _, frontButton *Button) {
	button.ClientOnX = frontButton.ClientOnX
	button.ClientOnY = frontButton.ClientOnY
	
	if button.Impl != nil {
		button.Impl.ButtonUpdated(stage, button, frontButton)
	}
	if button.OnUpdate != nil {
		button.OnUpdate(stage, frontButton)
	}
	if button.OnClick != nil {
		button.OnClick()
	}
}

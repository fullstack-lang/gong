package models

// MenuItem represents a context-menu action (or submenu) attached to an SVG shape or link.
type MenuItem struct {
	Name       string
	Icon       string
	IsDisabled bool
	SubItems   []*MenuItem

	OnClick func()
}

func (item *MenuItem) OnAfterUpdate(stage *Stage, _, frontItem *MenuItem) {
	if item.OnClick != nil {
		item.OnClick()
	}
}

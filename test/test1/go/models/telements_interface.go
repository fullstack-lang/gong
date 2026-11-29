package models

// TelementsIF demonstrates single-package polymorphic associations via GongInterfaceField
type TelementsIF interface {
	IsTelement()
	GetName() string
}

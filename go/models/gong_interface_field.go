package models

// GongInterfaceField represents a scalar interface field (e.g. `Source ArtElement`)
// or a slice-of-interface field (e.g. `Targets []NoteTarget`) on a GongStruct
// whose interface is satisfied by one or more concrete *GongStruct types in the package.
// swagger:model
type GongInterfaceField struct {
	Name string

	// InterfaceName is the Go identifier of the interface type in the models package
	InterfaceName string

	// GongInterface points to the resolved GongInterface metadata in ModelPkg
	GongInterface *GongInterface

	// IsSlice is true for `[]MyInterface` and false for scalar `MyInterface`
	IsSlice bool

	// ImplementingGongStructs holds the sorted list of concrete GongStructs in the package
	// that implement InterfaceName (computed via modelPkg.Implements)
	ImplementingGongStructs []*GongStruct

	// LegacyFieldNames holds optional legacy field names from //gong:legacy directives
	// so AST unmarshalling can transparently load older persisted stage files
	//gong:ignore
	LegacyFieldNames []string `gorm:"-"`

	// IsType denotes whether this association has a //gong:type directive (shallow branch copy)
	IsType bool

	Index int

	CompositeStructName string
	AbstractField
}

func (gongInterfaceField *GongInterfaceField) GetIndex() int {
	return gongInterfaceField.Index
}

func (gongInterfaceField *GongInterfaceField) GetCompositeStructName() string {
	return gongInterfaceField.CompositeStructName
}

package models

// GongInterface represents an exported non-empty, non-generic Go interface in the model package
// implemented by one or more concrete GongStructs.
type GongInterface struct {
	Name string

	ModelPkg *ModelPkg

	ImplementingGongStructs []*GongStruct
	GongInterfaceMethods    []*GongInterfaceMethod
}

// GongInterfaceMethod represents a method signature declared on or embedded in a GongInterface.
type GongInterfaceMethod struct {
	Name      string
	Signature string
}

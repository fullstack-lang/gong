// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type GongBasicField_WOP struct {
	// insertion point

	Name string

	BasicKindName string

	DeclaredType string

	CompositeStructName string

	IsAccordionStart bool

	AccordionName string

	IsAccordionEnd bool

	Index int

	IsTextArea bool

	IsBespokeWidth bool

	BespokeWidth int

	IsBespokeHeight bool

	BespokeHeight int
}

func (from *GongBasicField) GongCopyBasicFields(to *GongBasicField) {
	// insertion point
	to.Name = from.Name
	to.BasicKindName = from.BasicKindName
	to.DeclaredType = from.DeclaredType
	to.CompositeStructName = from.CompositeStructName
	to.IsAccordionStart = from.IsAccordionStart
	to.AccordionName = from.AccordionName
	to.IsAccordionEnd = from.IsAccordionEnd
	to.Index = from.Index
	to.IsTextArea = from.IsTextArea
	to.IsBespokeWidth = from.IsBespokeWidth
	to.BespokeWidth = from.BespokeWidth
	to.IsBespokeHeight = from.IsBespokeHeight
	to.BespokeHeight = from.BespokeHeight
}

type GongEnum_WOP struct {
	// insertion point

	Name string

	Type GongEnumType
}

func (from *GongEnum) GongCopyBasicFields(to *GongEnum) {
	// insertion point
	to.Name = from.Name
	to.Type = from.Type
}

type GongEnumValue_WOP struct {
	// insertion point

	Name string

	Value string
}

func (from *GongEnumValue) GongCopyBasicFields(to *GongEnumValue) {
	// insertion point
	*to = *from
}

type GongInterface_WOP struct {
	// insertion point

	Name string
}

func (from *GongInterface) GongCopyBasicFields(to *GongInterface) {
	// insertion point
	to.Name = from.Name
}

type GongInterfaceField_WOP struct {
	// insertion point

	Name string

	InterfaceName string

	IsSlice bool

	IsType bool

	Index int

	CompositeStructName string

	IsAccordionStart bool

	AccordionName string

	IsAccordionEnd bool
}

func (from *GongInterfaceField) GongCopyBasicFields(to *GongInterfaceField) {
	// insertion point
	to.Name = from.Name
	to.InterfaceName = from.InterfaceName
	to.IsSlice = from.IsSlice
	to.IsType = from.IsType
	to.Index = from.Index
	to.CompositeStructName = from.CompositeStructName
	to.IsAccordionStart = from.IsAccordionStart
	to.AccordionName = from.AccordionName
	to.IsAccordionEnd = from.IsAccordionEnd
}

type GongInterfaceMethod_WOP struct {
	// insertion point

	Name string

	Signature string
}

func (from *GongInterfaceMethod) GongCopyBasicFields(to *GongInterfaceMethod) {
	// insertion point
	*to = *from
}

type GongLink_WOP struct {
	// insertion point

	Name string

	Recv string

	ImportPath string
}

func (from *GongLink) GongCopyBasicFields(to *GongLink) {
	// insertion point
	*to = *from
}

type GongNote_WOP struct {
	// insertion point

	Name string

	Body string

	BodyHTML string
}

func (from *GongNote) GongCopyBasicFields(to *GongNote) {
	// insertion point
	to.Name = from.Name
	to.Body = from.Body
	to.BodyHTML = from.BodyHTML
}

type GongStruct_WOP struct {
	// insertion point

	Name string

	HasOnAfterUpdateSignature bool

	IsIgnoredForFront bool

	IsOmittedForMarshalling bool

	IsExported bool
}

func (from *GongStruct) GongCopyBasicFields(to *GongStruct) {
	// insertion point
	to.Name = from.Name
	to.HasOnAfterUpdateSignature = from.HasOnAfterUpdateSignature
	to.IsIgnoredForFront = from.IsIgnoredForFront
	to.IsOmittedForMarshalling = from.IsOmittedForMarshalling
	to.IsExported = from.IsExported
}

type GongTimeField_WOP struct {
	// insertion point

	Name string

	Index int

	CompositeStructName string

	IsAccordionStart bool

	AccordionName string

	IsAccordionEnd bool

	BespokeTimeFormat string

	TimeFormOnly bool
}

func (from *GongTimeField) GongCopyBasicFields(to *GongTimeField) {
	// insertion point
	*to = *from
}

type MetaReference_WOP struct {
	// insertion point

	Name string
}

func (from *MetaReference) GongCopyBasicFields(to *MetaReference) {
	// insertion point
	*to = *from
}

type ModelPkg_WOP struct {
	// insertion point

	Name string

	PkgGoName string

	PkgPath string

	PathToGoSubDirectory string

	OrmPkgGenPath string

	DbOrmPkgGenPath string

	DbLiteOrmPkgGenPath string

	DbPkgGenPath string

	ControllersPkgGenPath string

	FullstackPkgGenPath string

	StackPkgGenPath string

	Level1StackPkgGenPath string

	StaticPkgGenPath string

	ProbePkgGenPath string

	NgWorkspacePath string

	NgWorkspaceName string

	NgDataLibrarySourceCodeDirectory string

	NgSpecificLibrarySourceCodeDirectory string

	MaterialLibDatamodelTargetPath string
}

func (from *ModelPkg) GongCopyBasicFields(to *ModelPkg) {
	// insertion point
	*to = *from
}

type PointerToGongStructField_WOP struct {
	// insertion point

	Name string

	Index int

	CompositeStructName string

	IsAccordionStart bool

	AccordionName string

	IsAccordionEnd bool

	IsType bool
}

func (from *PointerToGongStructField) GongCopyBasicFields(to *PointerToGongStructField) {
	// insertion point
	to.Name = from.Name
	to.Index = from.Index
	to.CompositeStructName = from.CompositeStructName
	to.IsAccordionStart = from.IsAccordionStart
	to.AccordionName = from.AccordionName
	to.IsAccordionEnd = from.IsAccordionEnd
	to.IsType = from.IsType
}

type SliceOfPointerToGongStructField_WOP struct {
	// insertion point

	Name string

	Index int

	CompositeStructName string

	IsAccordionStart bool

	AccordionName string

	IsAccordionEnd bool
}

func (from *SliceOfPointerToGongStructField) GongCopyBasicFields(to *SliceOfPointerToGongStructField) {
	// insertion point
	to.Name = from.Name
	to.Index = from.Index
	to.CompositeStructName = from.CompositeStructName
	to.IsAccordionStart = from.IsAccordionStart
	to.AccordionName = from.AccordionName
	to.IsAccordionEnd = from.IsAccordionEnd
}

type StageSetField_WOP struct {
	// insertion point

	Name string

	PackageName string

	PackagePath string

	IsLocal bool

	ImportAlias string
}

func (from *StageSetField) GongCopyBasicFields(to *StageSetField) {
	// insertion point
	*to = *from
}

type StageSetModel_WOP struct {
	// insertion point

	Name string

	IsManual bool
}

func (from *StageSetModel) GongCopyBasicFields(to *StageSetModel) {
	// insertion point
	to.Name = from.Name
	to.IsManual = from.IsManual
}

// end of insertion point

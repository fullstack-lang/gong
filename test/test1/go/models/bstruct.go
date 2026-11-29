package models

// Bstruct demonstrate basic metabaron
//
//	swagger:model Bstruct
type Bstruct struct {
	Name string

	Floatfield, Floatfield2 float64

	Intfield int

	// swagger:ignore this field is ignored by gong generate
	Struct any `gorm:"-"` // instruction for gorm ORM

	// swagger:ignore
	// gong:ignore
	ToBeIgnored int
}

// presence of this function will let gong generates orchestrator code
func (bstruct *Bstruct) OnAfterUpdate(stage *Stage, stagedInstance, frontInstance *Bstruct) {

	//
}

func (*Bstruct) GongGetUUIDCustom(stage *Stage) string {
	return "deadbeef-dead-4bef-a555-000000000000"
}

// When serializing with UUID, it is possible to force the UUID computed by default
var _ (interface{ GongGetUUIDCustom(stage *Stage) string }) = (*Bstruct)(nil)

func (*Bstruct) IsTelement() {}

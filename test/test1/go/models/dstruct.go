package models

type Dstruct struct {
	Name string

	Anarrayofb []*Bstruct

	Gstruct  *Gstruct
	Gstructs []*Gstruct
}

func (*Dstruct) IsTelement() {}

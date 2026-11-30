// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for DatatypeKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (datatypekind DatatypeKind) ToString() (res string) {

	// migration of former implementation of enum
	switch datatypekind {
	// insertion code per enum code
	case DATATYPE_STRING:
		res = "STRING"
	case DATATYPE_XHTML:
		res = "XHTML"
	case DATATYPE_INTEGER:
		res = "INTEGER"
	case DATATYPE_REAL:
		res = "REAL"
	case DATATYPE_BOOLEAN:
		res = "BOOLEAN"
	case DATATYPE_DATE:
		res = "DATE"
	case DATATYPE_ENUMERATION:
		res = "ENUMERATION"
	}
	return
}

func (datatypekind *DatatypeKind) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "STRING":
		*datatypekind = DATATYPE_STRING
		return
	case "XHTML":
		*datatypekind = DATATYPE_XHTML
		return
	case "INTEGER":
		*datatypekind = DATATYPE_INTEGER
		return
	case "REAL":
		*datatypekind = DATATYPE_REAL
		return
	case "BOOLEAN":
		*datatypekind = DATATYPE_BOOLEAN
		return
	case "DATE":
		*datatypekind = DATATYPE_DATE
		return
	case "ENUMERATION":
		*datatypekind = DATATYPE_ENUMERATION
		return
	default:
		return errUnkownEnum
	}
}

func (datatypekind *DatatypeKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "DATATYPE_STRING":
		*datatypekind = DATATYPE_STRING
	case "DATATYPE_XHTML":
		*datatypekind = DATATYPE_XHTML
	case "DATATYPE_INTEGER":
		*datatypekind = DATATYPE_INTEGER
	case "DATATYPE_REAL":
		*datatypekind = DATATYPE_REAL
	case "DATATYPE_BOOLEAN":
		*datatypekind = DATATYPE_BOOLEAN
	case "DATATYPE_DATE":
		*datatypekind = DATATYPE_DATE
	case "DATATYPE_ENUMERATION":
		*datatypekind = DATATYPE_ENUMERATION
	default:
		err = errUnkownEnum
	}
	return
}

func (datatypekind *DatatypeKind) ToCodeString() (res string) {

	switch *datatypekind {
	// insertion code per enum code
	case DATATYPE_STRING:
		res = "DATATYPE_STRING"
	case DATATYPE_XHTML:
		res = "DATATYPE_XHTML"
	case DATATYPE_INTEGER:
		res = "DATATYPE_INTEGER"
	case DATATYPE_REAL:
		res = "DATATYPE_REAL"
	case DATATYPE_BOOLEAN:
		res = "DATATYPE_BOOLEAN"
	case DATATYPE_DATE:
		res = "DATATYPE_DATE"
	case DATATYPE_ENUMERATION:
		res = "DATATYPE_ENUMERATION"
	}
	return
}

func (datatypekind DatatypeKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "DATATYPE_STRING")
	res = append(res, "DATATYPE_XHTML")
	res = append(res, "DATATYPE_INTEGER")
	res = append(res, "DATATYPE_REAL")
	res = append(res, "DATATYPE_BOOLEAN")
	res = append(res, "DATATYPE_DATE")
	res = append(res, "DATATYPE_ENUMERATION")

	return
}

func (datatypekind DatatypeKind) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "STRING")
	res = append(res, "XHTML")
	res = append(res, "INTEGER")
	res = append(res, "REAL")
	res = append(res, "BOOLEAN")
	res = append(res, "DATE")
	res = append(res, "ENUMERATION")

	return
}

// Utility function for LayoutDirection
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (layoutdirection LayoutDirection) ToInt() (res int) {

	// migration of former implementation of enum
	switch layoutdirection {
	// insertion code per enum code
	case Vertical:
		res = 0
	case Horizontal:
		res = 1
	}
	return
}

func (layoutdirection *LayoutDirection) FromInt(input int) (err error) {

	switch input {
	// insertion code per enum code
	case 0:
		*layoutdirection = Vertical
		return
	case 1:
		*layoutdirection = Horizontal
		return
	default:
		return errUnkownEnum
	}
}

func (layoutdirection *LayoutDirection) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Vertical":
		*layoutdirection = Vertical
	case "Horizontal":
		*layoutdirection = Horizontal
	default:
		err = errUnkownEnum
	}
	return
}

func (layoutdirection *LayoutDirection) ToCodeString() (res string) {

	switch *layoutdirection {
	// insertion code per enum code
	case Vertical:
		res = "Vertical"
	case Horizontal:
		res = "Horizontal"
	}
	return
}

func (layoutdirection LayoutDirection) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Vertical")
	res = append(res, "Horizontal")

	return
}

func (layoutdirection LayoutDirection) CodeValues() (res []int) {

	res = make([]int, 0)

	// insertion code per enum code
	res = append(res, 0)
	res = append(res, 1)

	return
}

// Utility function for OrientationType
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (orientationtype OrientationType) ToString() (res string) {

	// migration of former implementation of enum
	switch orientationtype {
	// insertion code per enum code
	case ORIENTATION_HORIZONTAL:
		res = "ORIENTATION_HORIZONTAL"
	case ORIENTATION_VERTICAL:
		res = "ORIENTATION_VERTICAL"
	}
	return
}

func (orientationtype *OrientationType) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ORIENTATION_HORIZONTAL":
		*orientationtype = ORIENTATION_HORIZONTAL
		return
	case "ORIENTATION_VERTICAL":
		*orientationtype = ORIENTATION_VERTICAL
		return
	default:
		return errUnkownEnum
	}
}

func (orientationtype *OrientationType) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ORIENTATION_HORIZONTAL":
		*orientationtype = ORIENTATION_HORIZONTAL
	case "ORIENTATION_VERTICAL":
		*orientationtype = ORIENTATION_VERTICAL
	default:
		err = errUnkownEnum
	}
	return
}

func (orientationtype *OrientationType) ToCodeString() (res string) {

	switch *orientationtype {
	// insertion code per enum code
	case ORIENTATION_HORIZONTAL:
		res = "ORIENTATION_HORIZONTAL"
	case ORIENTATION_VERTICAL:
		res = "ORIENTATION_VERTICAL"
	}
	return
}

func (orientationtype OrientationType) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ORIENTATION_HORIZONTAL")
	res = append(res, "ORIENTATION_VERTICAL")

	return
}

func (orientationtype OrientationType) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ORIENTATION_HORIZONTAL")
	res = append(res, "ORIENTATION_VERTICAL")

	return
}

// end of insertion point for enum utility functions

type GongstructEnumStringField interface {
	Codes() []string
	CodeValues() []string
	ToString() string
}

type GongEnumStringPointer interface {
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumStringField = GongEnumStringPointer

type GongstructEnumIntField interface {
	int | LayoutDirection
	Codes() []string
	CodeValues() []int
}

type GongEnumIntPointer interface {
	//insertion point for pointers to enum int types | *LayoutDirection
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumIntField = GongEnumIntPointer

// Last line of the template

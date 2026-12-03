// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for InclusionRole
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (inclusionrole InclusionRole) ToString() (res string) {

	// migration of former implementation of enum
	switch inclusionrole {
	// insertion code per enum code
	case ROLE_ADDRESSES:
		res = "Addresses"
	case ROLE_SPECIFIES_TABLE:
		res = "SpecifiesTable"
	case ROLE_DEFINES_VIEWPOINT:
		res = "DefinesViewpoint"
	case ROLE_SUMMARIZES:
		res = "Summarizes"
	}
	return
}

func (inclusionrole *InclusionRole) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Addresses":
		*inclusionrole = ROLE_ADDRESSES
		return
	case "SpecifiesTable":
		*inclusionrole = ROLE_SPECIFIES_TABLE
		return
	case "DefinesViewpoint":
		*inclusionrole = ROLE_DEFINES_VIEWPOINT
		return
	case "Summarizes":
		*inclusionrole = ROLE_SUMMARIZES
		return
	default:
		return errUnkownEnum
	}
}

func (inclusionrole *InclusionRole) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ROLE_ADDRESSES":
		*inclusionrole = ROLE_ADDRESSES
	case "ROLE_SPECIFIES_TABLE":
		*inclusionrole = ROLE_SPECIFIES_TABLE
	case "ROLE_DEFINES_VIEWPOINT":
		*inclusionrole = ROLE_DEFINES_VIEWPOINT
	case "ROLE_SUMMARIZES":
		*inclusionrole = ROLE_SUMMARIZES
	default:
		err = errUnkownEnum
	}
	return
}

func (inclusionrole *InclusionRole) ToCodeString() (res string) {

	switch *inclusionrole {
	// insertion code per enum code
	case ROLE_ADDRESSES:
		res = "ROLE_ADDRESSES"
	case ROLE_SPECIFIES_TABLE:
		res = "ROLE_SPECIFIES_TABLE"
	case ROLE_DEFINES_VIEWPOINT:
		res = "ROLE_DEFINES_VIEWPOINT"
	case ROLE_SUMMARIZES:
		res = "ROLE_SUMMARIZES"
	}
	return
}

func (inclusionrole InclusionRole) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ROLE_ADDRESSES")
	res = append(res, "ROLE_SPECIFIES_TABLE")
	res = append(res, "ROLE_DEFINES_VIEWPOINT")
	res = append(res, "ROLE_SUMMARIZES")

	return
}

func (inclusionrole InclusionRole) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Addresses")
	res = append(res, "SpecifiesTable")
	res = append(res, "DefinesViewpoint")
	res = append(res, "Summarizes")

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

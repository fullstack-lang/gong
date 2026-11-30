// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for AllocationRole
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (allocationrole AllocationRole) ToString() (res string) {

	// migration of former implementation of enum
	switch allocationrole {
	// insertion code per enum code
	case ALLOC_REALIZES:
		res = "Realizes"
	case ALLOC_HOSTS:
		res = "Hosts"
	case ALLOC_OPERATES:
		res = "Operates"
	case ALLOC_INTERFACES:
		res = "Interfaces"
	}
	return
}

func (allocationrole *AllocationRole) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Realizes":
		*allocationrole = ALLOC_REALIZES
		return
	case "Hosts":
		*allocationrole = ALLOC_HOSTS
		return
	case "Operates":
		*allocationrole = ALLOC_OPERATES
		return
	case "Interfaces":
		*allocationrole = ALLOC_INTERFACES
		return
	default:
		return errUnkownEnum
	}
}

func (allocationrole *AllocationRole) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "ALLOC_REALIZES":
		*allocationrole = ALLOC_REALIZES
	case "ALLOC_HOSTS":
		*allocationrole = ALLOC_HOSTS
	case "ALLOC_OPERATES":
		*allocationrole = ALLOC_OPERATES
	case "ALLOC_INTERFACES":
		*allocationrole = ALLOC_INTERFACES
	default:
		err = errUnkownEnum
	}
	return
}

func (allocationrole *AllocationRole) ToCodeString() (res string) {

	switch *allocationrole {
	// insertion code per enum code
	case ALLOC_REALIZES:
		res = "ALLOC_REALIZES"
	case ALLOC_HOSTS:
		res = "ALLOC_HOSTS"
	case ALLOC_OPERATES:
		res = "ALLOC_OPERATES"
	case ALLOC_INTERFACES:
		res = "ALLOC_INTERFACES"
	}
	return
}

func (allocationrole AllocationRole) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "ALLOC_REALIZES")
	res = append(res, "ALLOC_HOSTS")
	res = append(res, "ALLOC_OPERATES")
	res = append(res, "ALLOC_INTERFACES")

	return
}

func (allocationrole AllocationRole) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Realizes")
	res = append(res, "Hosts")
	res = append(res, "Operates")
	res = append(res, "Interfaces")

	return
}

// Utility function for DataMappingKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (datamappingkind DataMappingKind) ToString() (res string) {

	// migration of former implementation of enum
	switch datamappingkind {
	// insertion code per enum code
	case DATA_EQUIVALENT:
		res = "Equivalent"
	case DATA_REFINES:
		res = "Refines"
	case DATA_ENCAPSULATES:
		res = "Encapsulates"
	case DATA_PROJECTS:
		res = "Projects"
	}
	return
}

func (datamappingkind *DataMappingKind) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Equivalent":
		*datamappingkind = DATA_EQUIVALENT
		return
	case "Refines":
		*datamappingkind = DATA_REFINES
		return
	case "Encapsulates":
		*datamappingkind = DATA_ENCAPSULATES
		return
	case "Projects":
		*datamappingkind = DATA_PROJECTS
		return
	default:
		return errUnkownEnum
	}
}

func (datamappingkind *DataMappingKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "DATA_EQUIVALENT":
		*datamappingkind = DATA_EQUIVALENT
	case "DATA_REFINES":
		*datamappingkind = DATA_REFINES
	case "DATA_ENCAPSULATES":
		*datamappingkind = DATA_ENCAPSULATES
	case "DATA_PROJECTS":
		*datamappingkind = DATA_PROJECTS
	default:
		err = errUnkownEnum
	}
	return
}

func (datamappingkind *DataMappingKind) ToCodeString() (res string) {

	switch *datamappingkind {
	// insertion code per enum code
	case DATA_EQUIVALENT:
		res = "DATA_EQUIVALENT"
	case DATA_REFINES:
		res = "DATA_REFINES"
	case DATA_ENCAPSULATES:
		res = "DATA_ENCAPSULATES"
	case DATA_PROJECTS:
		res = "DATA_PROJECTS"
	}
	return
}

func (datamappingkind DataMappingKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "DATA_EQUIVALENT")
	res = append(res, "DATA_REFINES")
	res = append(res, "DATA_ENCAPSULATES")
	res = append(res, "DATA_PROJECTS")

	return
}

func (datamappingkind DataMappingKind) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Equivalent")
	res = append(res, "Refines")
	res = append(res, "Encapsulates")
	res = append(res, "Projects")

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

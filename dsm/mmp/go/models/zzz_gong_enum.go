// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for CaptureConceptKind
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (captureconceptkind CaptureConceptKind) ToString() (res string) {

	// migration of former implementation of enum
	switch captureconceptkind {
	// insertion code per enum code
	case CONCEPT_STAKEHOLDERS:
		res = "Stakeholders"
	case CONCEPT_CONCERNS:
		res = "Concerns"
	case CONCEPT_DELIVERABLES:
		res = "Deliverables"
	case CONCEPT_VIEWS:
		res = "Views"
	case CONCEPT_CONCEPTS:
		res = "Concepts"
	case CONCEPT_REQUIREMENTS:
		res = "Requirements"
	case CONCEPT_NOTES:
		res = "Notes"
	case CONCEPT_DIAGRAMS:
		res = "Diagrams"
	}
	return
}

func (captureconceptkind *CaptureConceptKind) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Stakeholders":
		*captureconceptkind = CONCEPT_STAKEHOLDERS
		return
	case "Concerns":
		*captureconceptkind = CONCEPT_CONCERNS
		return
	case "Deliverables":
		*captureconceptkind = CONCEPT_DELIVERABLES
		return
	case "Views":
		*captureconceptkind = CONCEPT_VIEWS
		return
	case "Concepts":
		*captureconceptkind = CONCEPT_CONCEPTS
		return
	case "Requirements":
		*captureconceptkind = CONCEPT_REQUIREMENTS
		return
	case "Notes":
		*captureconceptkind = CONCEPT_NOTES
		return
	case "Diagrams":
		*captureconceptkind = CONCEPT_DIAGRAMS
		return
	default:
		return errUnkownEnum
	}
}

func (captureconceptkind *CaptureConceptKind) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "CONCEPT_STAKEHOLDERS":
		*captureconceptkind = CONCEPT_STAKEHOLDERS
	case "CONCEPT_CONCERNS":
		*captureconceptkind = CONCEPT_CONCERNS
	case "CONCEPT_DELIVERABLES":
		*captureconceptkind = CONCEPT_DELIVERABLES
	case "CONCEPT_VIEWS":
		*captureconceptkind = CONCEPT_VIEWS
	case "CONCEPT_CONCEPTS":
		*captureconceptkind = CONCEPT_CONCEPTS
	case "CONCEPT_REQUIREMENTS":
		*captureconceptkind = CONCEPT_REQUIREMENTS
	case "CONCEPT_NOTES":
		*captureconceptkind = CONCEPT_NOTES
	case "CONCEPT_DIAGRAMS":
		*captureconceptkind = CONCEPT_DIAGRAMS
	default:
		err = errUnkownEnum
	}
	return
}

func (captureconceptkind *CaptureConceptKind) ToCodeString() (res string) {

	switch *captureconceptkind {
	// insertion code per enum code
	case CONCEPT_STAKEHOLDERS:
		res = "CONCEPT_STAKEHOLDERS"
	case CONCEPT_CONCERNS:
		res = "CONCEPT_CONCERNS"
	case CONCEPT_DELIVERABLES:
		res = "CONCEPT_DELIVERABLES"
	case CONCEPT_VIEWS:
		res = "CONCEPT_VIEWS"
	case CONCEPT_CONCEPTS:
		res = "CONCEPT_CONCEPTS"
	case CONCEPT_REQUIREMENTS:
		res = "CONCEPT_REQUIREMENTS"
	case CONCEPT_NOTES:
		res = "CONCEPT_NOTES"
	case CONCEPT_DIAGRAMS:
		res = "CONCEPT_DIAGRAMS"
	}
	return
}

func (captureconceptkind CaptureConceptKind) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "CONCEPT_STAKEHOLDERS")
	res = append(res, "CONCEPT_CONCERNS")
	res = append(res, "CONCEPT_DELIVERABLES")
	res = append(res, "CONCEPT_VIEWS")
	res = append(res, "CONCEPT_CONCEPTS")
	res = append(res, "CONCEPT_REQUIREMENTS")
	res = append(res, "CONCEPT_NOTES")
	res = append(res, "CONCEPT_DIAGRAMS")

	return
}

func (captureconceptkind CaptureConceptKind) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Stakeholders")
	res = append(res, "Concerns")
	res = append(res, "Deliverables")
	res = append(res, "Views")
	res = append(res, "Concepts")
	res = append(res, "Requirements")
	res = append(res, "Notes")
	res = append(res, "Diagrams")

	return
}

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

// Utility function for MmpLanguage
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (mmplanguage MmpLanguage) ToString() (res string) {

	// migration of former implementation of enum
	switch mmplanguage {
	// insertion code per enum code
	case LANG_EN:
		res = "English"
	case LANG_FR:
		res = "Français"
	}
	return
}

func (mmplanguage *MmpLanguage) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "English":
		*mmplanguage = LANG_EN
		return
	case "Français":
		*mmplanguage = LANG_FR
		return
	default:
		return errUnkownEnum
	}
}

func (mmplanguage *MmpLanguage) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "LANG_EN":
		*mmplanguage = LANG_EN
	case "LANG_FR":
		*mmplanguage = LANG_FR
	default:
		err = errUnkownEnum
	}
	return
}

func (mmplanguage *MmpLanguage) ToCodeString() (res string) {

	switch *mmplanguage {
	// insertion code per enum code
	case LANG_EN:
		res = "LANG_EN"
	case LANG_FR:
		res = "LANG_FR"
	}
	return
}

func (mmplanguage MmpLanguage) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "LANG_EN")
	res = append(res, "LANG_FR")

	return
}

func (mmplanguage MmpLanguage) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "English")
	res = append(res, "Français")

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

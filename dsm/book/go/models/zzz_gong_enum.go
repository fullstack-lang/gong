// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for ImageFormat
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (imageformat ImageFormat) ToString() (res string) {

	// migration of former implementation of enum
	switch imageformat {
	// insertion code per enum code
	case IMAGE_SVG:
		res = "SVG"
	case IMAGE_PNG:
		res = "PNG"
	case IMAGE_JPG:
		res = "JPG"
	}
	return
}

func (imageformat *ImageFormat) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "SVG":
		*imageformat = IMAGE_SVG
		return
	case "PNG":
		*imageformat = IMAGE_PNG
		return
	case "JPG":
		*imageformat = IMAGE_JPG
		return
	default:
		return errUnkownEnum
	}
}

func (imageformat *ImageFormat) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "IMAGE_SVG":
		*imageformat = IMAGE_SVG
	case "IMAGE_PNG":
		*imageformat = IMAGE_PNG
	case "IMAGE_JPG":
		*imageformat = IMAGE_JPG
	default:
		err = errUnkownEnum
	}
	return
}

func (imageformat *ImageFormat) ToCodeString() (res string) {

	switch *imageformat {
	// insertion code per enum code
	case IMAGE_SVG:
		res = "IMAGE_SVG"
	case IMAGE_PNG:
		res = "IMAGE_PNG"
	case IMAGE_JPG:
		res = "IMAGE_JPG"
	}
	return
}

func (imageformat ImageFormat) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "IMAGE_SVG")
	res = append(res, "IMAGE_PNG")
	res = append(res, "IMAGE_JPG")

	return
}

func (imageformat ImageFormat) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "SVG")
	res = append(res, "PNG")
	res = append(res, "JPG")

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

// Utility function for ParagraphStyle
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (paragraphstyle ParagraphStyle) ToString() (res string) {

	// migration of former implementation of enum
	switch paragraphstyle {
	// insertion code per enum code
	case PARA_NORMAL:
		res = "Normal"
	case PARA_CALLOUT_NOTE:
		res = "Note"
	case PARA_CALLOUT_IMPORTANT:
		res = "Important"
	case PARA_TABLE:
		res = "Table"
	}
	return
}

func (paragraphstyle *ParagraphStyle) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Normal":
		*paragraphstyle = PARA_NORMAL
		return
	case "Note":
		*paragraphstyle = PARA_CALLOUT_NOTE
		return
	case "Important":
		*paragraphstyle = PARA_CALLOUT_IMPORTANT
		return
	case "Table":
		*paragraphstyle = PARA_TABLE
		return
	default:
		return errUnkownEnum
	}
}

func (paragraphstyle *ParagraphStyle) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "PARA_NORMAL":
		*paragraphstyle = PARA_NORMAL
	case "PARA_CALLOUT_NOTE":
		*paragraphstyle = PARA_CALLOUT_NOTE
	case "PARA_CALLOUT_IMPORTANT":
		*paragraphstyle = PARA_CALLOUT_IMPORTANT
	case "PARA_TABLE":
		*paragraphstyle = PARA_TABLE
	default:
		err = errUnkownEnum
	}
	return
}

func (paragraphstyle *ParagraphStyle) ToCodeString() (res string) {

	switch *paragraphstyle {
	// insertion code per enum code
	case PARA_NORMAL:
		res = "PARA_NORMAL"
	case PARA_CALLOUT_NOTE:
		res = "PARA_CALLOUT_NOTE"
	case PARA_CALLOUT_IMPORTANT:
		res = "PARA_CALLOUT_IMPORTANT"
	case PARA_TABLE:
		res = "PARA_TABLE"
	}
	return
}

func (paragraphstyle ParagraphStyle) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "PARA_NORMAL")
	res = append(res, "PARA_CALLOUT_NOTE")
	res = append(res, "PARA_CALLOUT_IMPORTANT")
	res = append(res, "PARA_TABLE")

	return
}

func (paragraphstyle ParagraphStyle) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Normal")
	res = append(res, "Note")
	res = append(res, "Important")
	res = append(res, "Table")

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

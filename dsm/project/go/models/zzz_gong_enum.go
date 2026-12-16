// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for CompletionEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (completionenum CompletionEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch completionenum {
	// insertion code per enum code
	case PERCENT_100:
		res = "100 %"
	case PERCENT_075:
		res = "75 %"
	case PERCENT_050:
		res = "50 %"
	case PERCENT_025:
		res = "25 %"
	case PERCENT_000:
		res = "0 %"
	}
	return
}

func (completionenum *CompletionEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "100 %":
		*completionenum = PERCENT_100
		return
	case "75 %":
		*completionenum = PERCENT_075
		return
	case "50 %":
		*completionenum = PERCENT_050
		return
	case "25 %":
		*completionenum = PERCENT_025
		return
	case "0 %":
		*completionenum = PERCENT_000
		return
	default:
		return errUnkownEnum
	}
}

func (completionenum *CompletionEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "PERCENT_100":
		*completionenum = PERCENT_100
	case "PERCENT_075":
		*completionenum = PERCENT_075
	case "PERCENT_050":
		*completionenum = PERCENT_050
	case "PERCENT_025":
		*completionenum = PERCENT_025
	case "PERCENT_000":
		*completionenum = PERCENT_000
	default:
		err = errUnkownEnum
	}
	return
}

func (completionenum *CompletionEnum) ToCodeString() (res string) {

	switch *completionenum {
	// insertion code per enum code
	case PERCENT_100:
		res = "PERCENT_100"
	case PERCENT_075:
		res = "PERCENT_075"
	case PERCENT_050:
		res = "PERCENT_050"
	case PERCENT_025:
		res = "PERCENT_025"
	case PERCENT_000:
		res = "PERCENT_000"
	}
	return
}

func (completionenum CompletionEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "PERCENT_100")
	res = append(res, "PERCENT_075")
	res = append(res, "PERCENT_050")
	res = append(res, "PERCENT_025")
	res = append(res, "PERCENT_000")

	return
}

func (completionenum CompletionEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "100 %")
	res = append(res, "75 %")
	res = append(res, "50 %")
	res = append(res, "25 %")
	res = append(res, "0 %")

	return
}

// Utility function for DependencyTypeEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (dependencytypeenum DependencyTypeEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch dependencytypeenum {
	// insertion code per enum code
	case NO_DEPENDENCY:
		res = "NO_DEPENDENCY"
	case FINISH_TO_START:
		res = "FINISH_TO_START"
	case START_TO_START:
		res = "START_TO_START"
	case FINISH_TO_FINISH:
		res = "FINISH_TO_FINISH"
	case START_TO_FINISH:
		res = "START_TO_FINISH"
	}
	return
}

func (dependencytypeenum *DependencyTypeEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "NO_DEPENDENCY":
		*dependencytypeenum = NO_DEPENDENCY
		return
	case "FINISH_TO_START":
		*dependencytypeenum = FINISH_TO_START
		return
	case "START_TO_START":
		*dependencytypeenum = START_TO_START
		return
	case "FINISH_TO_FINISH":
		*dependencytypeenum = FINISH_TO_FINISH
		return
	case "START_TO_FINISH":
		*dependencytypeenum = START_TO_FINISH
		return
	default:
		return errUnkownEnum
	}
}

func (dependencytypeenum *DependencyTypeEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "NO_DEPENDENCY":
		*dependencytypeenum = NO_DEPENDENCY
	case "FINISH_TO_START":
		*dependencytypeenum = FINISH_TO_START
	case "START_TO_START":
		*dependencytypeenum = START_TO_START
	case "FINISH_TO_FINISH":
		*dependencytypeenum = FINISH_TO_FINISH
	case "START_TO_FINISH":
		*dependencytypeenum = START_TO_FINISH
	default:
		err = errUnkownEnum
	}
	return
}

func (dependencytypeenum *DependencyTypeEnum) ToCodeString() (res string) {

	switch *dependencytypeenum {
	// insertion code per enum code
	case NO_DEPENDENCY:
		res = "NO_DEPENDENCY"
	case FINISH_TO_START:
		res = "FINISH_TO_START"
	case START_TO_START:
		res = "START_TO_START"
	case FINISH_TO_FINISH:
		res = "FINISH_TO_FINISH"
	case START_TO_FINISH:
		res = "START_TO_FINISH"
	}
	return
}

func (dependencytypeenum DependencyTypeEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "NO_DEPENDENCY")
	res = append(res, "FINISH_TO_START")
	res = append(res, "START_TO_START")
	res = append(res, "FINISH_TO_FINISH")
	res = append(res, "START_TO_FINISH")

	return
}

func (dependencytypeenum DependencyTypeEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "NO_DEPENDENCY")
	res = append(res, "FINISH_TO_START")
	res = append(res, "START_TO_START")
	res = append(res, "FINISH_TO_FINISH")
	res = append(res, "START_TO_FINISH")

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

// Utility function for RACIEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (racienum RACIEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch racienum {
	// insertion code per enum code
	case RACI_NONE:
		res = "NONE"
	case RACI_RESPONSIBLE:
		res = "R"
	case RACI_ACCOUNTABLE:
		res = "A"
	case RACI_RESPONSIBLE_ACCOUNTABLE:
		res = "R/A"
	case RACI_CONSULTED:
		res = "C"
	case RACI_INFORMED:
		res = "I"
	}
	return
}

func (racienum *RACIEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "NONE":
		*racienum = RACI_NONE
		return
	case "R":
		*racienum = RACI_RESPONSIBLE
		return
	case "A":
		*racienum = RACI_ACCOUNTABLE
		return
	case "R/A":
		*racienum = RACI_RESPONSIBLE_ACCOUNTABLE
		return
	case "C":
		*racienum = RACI_CONSULTED
		return
	case "I":
		*racienum = RACI_INFORMED
		return
	default:
		return errUnkownEnum
	}
}

func (racienum *RACIEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "RACI_NONE":
		*racienum = RACI_NONE
	case "RACI_RESPONSIBLE":
		*racienum = RACI_RESPONSIBLE
	case "RACI_ACCOUNTABLE":
		*racienum = RACI_ACCOUNTABLE
	case "RACI_RESPONSIBLE_ACCOUNTABLE":
		*racienum = RACI_RESPONSIBLE_ACCOUNTABLE
	case "RACI_CONSULTED":
		*racienum = RACI_CONSULTED
	case "RACI_INFORMED":
		*racienum = RACI_INFORMED
	default:
		err = errUnkownEnum
	}
	return
}

func (racienum *RACIEnum) ToCodeString() (res string) {

	switch *racienum {
	// insertion code per enum code
	case RACI_NONE:
		res = "RACI_NONE"
	case RACI_RESPONSIBLE:
		res = "RACI_RESPONSIBLE"
	case RACI_ACCOUNTABLE:
		res = "RACI_ACCOUNTABLE"
	case RACI_RESPONSIBLE_ACCOUNTABLE:
		res = "RACI_RESPONSIBLE_ACCOUNTABLE"
	case RACI_CONSULTED:
		res = "RACI_CONSULTED"
	case RACI_INFORMED:
		res = "RACI_INFORMED"
	}
	return
}

func (racienum RACIEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "RACI_NONE")
	res = append(res, "RACI_RESPONSIBLE")
	res = append(res, "RACI_ACCOUNTABLE")
	res = append(res, "RACI_RESPONSIBLE_ACCOUNTABLE")
	res = append(res, "RACI_CONSULTED")
	res = append(res, "RACI_INFORMED")

	return
}

func (racienum RACIEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "NONE")
	res = append(res, "R")
	res = append(res, "A")
	res = append(res, "R/A")
	res = append(res, "C")
	res = append(res, "I")

	return
}

// Utility function for TextPositionEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (textpositionenum TextPositionEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch textpositionenum {
	// insertion code per enum code
	case TEXT_POSITION_TOP:
		res = "POSITION_TOP"
	case TEXT_POSITION_BOTTOM:
		res = "POSITION_BOTTOM"
	case TEXT_POSITION_LEFT:
		res = "POSITION_LEFT"
	case TEXT_POSITION_RIGHT:
		res = "POSITION_RIGHT"
	case TEXT_POSITION_CENTER:
		res = "POSITION_CENTER"
	}
	return
}

func (textpositionenum *TextPositionEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "POSITION_TOP":
		*textpositionenum = TEXT_POSITION_TOP
		return
	case "POSITION_BOTTOM":
		*textpositionenum = TEXT_POSITION_BOTTOM
		return
	case "POSITION_LEFT":
		*textpositionenum = TEXT_POSITION_LEFT
		return
	case "POSITION_RIGHT":
		*textpositionenum = TEXT_POSITION_RIGHT
		return
	case "POSITION_CENTER":
		*textpositionenum = TEXT_POSITION_CENTER
		return
	default:
		return errUnkownEnum
	}
}

func (textpositionenum *TextPositionEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "TEXT_POSITION_TOP":
		*textpositionenum = TEXT_POSITION_TOP
	case "TEXT_POSITION_BOTTOM":
		*textpositionenum = TEXT_POSITION_BOTTOM
	case "TEXT_POSITION_LEFT":
		*textpositionenum = TEXT_POSITION_LEFT
	case "TEXT_POSITION_RIGHT":
		*textpositionenum = TEXT_POSITION_RIGHT
	case "TEXT_POSITION_CENTER":
		*textpositionenum = TEXT_POSITION_CENTER
	default:
		err = errUnkownEnum
	}
	return
}

func (textpositionenum *TextPositionEnum) ToCodeString() (res string) {

	switch *textpositionenum {
	// insertion code per enum code
	case TEXT_POSITION_TOP:
		res = "TEXT_POSITION_TOP"
	case TEXT_POSITION_BOTTOM:
		res = "TEXT_POSITION_BOTTOM"
	case TEXT_POSITION_LEFT:
		res = "TEXT_POSITION_LEFT"
	case TEXT_POSITION_RIGHT:
		res = "TEXT_POSITION_RIGHT"
	case TEXT_POSITION_CENTER:
		res = "TEXT_POSITION_CENTER"
	}
	return
}

func (textpositionenum TextPositionEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "TEXT_POSITION_TOP")
	res = append(res, "TEXT_POSITION_BOTTOM")
	res = append(res, "TEXT_POSITION_LEFT")
	res = append(res, "TEXT_POSITION_RIGHT")
	res = append(res, "TEXT_POSITION_CENTER")

	return
}

func (textpositionenum TextPositionEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "POSITION_TOP")
	res = append(res, "POSITION_BOTTOM")
	res = append(res, "POSITION_LEFT")
	res = append(res, "POSITION_RIGHT")
	res = append(res, "POSITION_CENTER")

	return
}

// Utility function for TimeDiagramTypeEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (timediagramtypeenum TimeDiagramTypeEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch timediagramtypeenum {
	// insertion code per enum code
	case TIME_DIAGRAM_TASK_GROUPS:
		res = "TASK_GROUPS"
	case TIME_DIAGRAM_RESOURCE_CONTRIBUTION:
		res = "RESOURCE_CONTRIBUTION"
	}
	return
}

func (timediagramtypeenum *TimeDiagramTypeEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "TASK_GROUPS":
		*timediagramtypeenum = TIME_DIAGRAM_TASK_GROUPS
		return
	case "RESOURCE_CONTRIBUTION":
		*timediagramtypeenum = TIME_DIAGRAM_RESOURCE_CONTRIBUTION
		return
	default:
		return errUnkownEnum
	}
}

func (timediagramtypeenum *TimeDiagramTypeEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "TIME_DIAGRAM_TASK_GROUPS":
		*timediagramtypeenum = TIME_DIAGRAM_TASK_GROUPS
	case "TIME_DIAGRAM_RESOURCE_CONTRIBUTION":
		*timediagramtypeenum = TIME_DIAGRAM_RESOURCE_CONTRIBUTION
	default:
		err = errUnkownEnum
	}
	return
}

func (timediagramtypeenum *TimeDiagramTypeEnum) ToCodeString() (res string) {

	switch *timediagramtypeenum {
	// insertion code per enum code
	case TIME_DIAGRAM_TASK_GROUPS:
		res = "TIME_DIAGRAM_TASK_GROUPS"
	case TIME_DIAGRAM_RESOURCE_CONTRIBUTION:
		res = "TIME_DIAGRAM_RESOURCE_CONTRIBUTION"
	}
	return
}

func (timediagramtypeenum TimeDiagramTypeEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "TIME_DIAGRAM_TASK_GROUPS")
	res = append(res, "TIME_DIAGRAM_RESOURCE_CONTRIBUTION")

	return
}

func (timediagramtypeenum TimeDiagramTypeEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "TASK_GROUPS")
	res = append(res, "RESOURCE_CONTRIBUTION")

	return
}

// Utility function for TimeStepScaleEnum
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (timestepscaleenum TimeStepScaleEnum) ToString() (res string) {

	// migration of former implementation of enum
	switch timestepscaleenum {
	// insertion code per enum code
	case NONE:
		res = "NONE"
	case YEARS:
		res = "YEARS"
	case MONTHS:
		res = "MONTHS"
	case WEEKS:
		res = "WEEKS"
	case DAYS:
		res = "DAYS"
	}
	return
}

func (timestepscaleenum *TimeStepScaleEnum) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "NONE":
		*timestepscaleenum = NONE
		return
	case "YEARS":
		*timestepscaleenum = YEARS
		return
	case "MONTHS":
		*timestepscaleenum = MONTHS
		return
	case "WEEKS":
		*timestepscaleenum = WEEKS
		return
	case "DAYS":
		*timestepscaleenum = DAYS
		return
	default:
		return errUnkownEnum
	}
}

func (timestepscaleenum *TimeStepScaleEnum) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "NONE":
		*timestepscaleenum = NONE
	case "YEARS":
		*timestepscaleenum = YEARS
	case "MONTHS":
		*timestepscaleenum = MONTHS
	case "WEEKS":
		*timestepscaleenum = WEEKS
	case "DAYS":
		*timestepscaleenum = DAYS
	default:
		err = errUnkownEnum
	}
	return
}

func (timestepscaleenum *TimeStepScaleEnum) ToCodeString() (res string) {

	switch *timestepscaleenum {
	// insertion code per enum code
	case NONE:
		res = "NONE"
	case YEARS:
		res = "YEARS"
	case MONTHS:
		res = "MONTHS"
	case WEEKS:
		res = "WEEKS"
	case DAYS:
		res = "DAYS"
	}
	return
}

func (timestepscaleenum TimeStepScaleEnum) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "NONE")
	res = append(res, "YEARS")
	res = append(res, "MONTHS")
	res = append(res, "WEEKS")
	res = append(res, "DAYS")

	return
}

func (timestepscaleenum TimeStepScaleEnum) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "NONE")
	res = append(res, "YEARS")
	res = append(res, "MONTHS")
	res = append(res, "WEEKS")
	res = append(res, "DAYS")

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

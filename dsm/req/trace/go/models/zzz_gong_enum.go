// generated code - do not edit
package models

// insertion point of enum utility functions
// Utility function for VerificationMethod
// if enum values are string, it is stored with the value
// if enum values are int, they are stored with the code of the value
func (verificationmethod VerificationMethod) ToString() (res string) {

	// migration of former implementation of enum
	switch verificationmethod {
	// insertion code per enum code
	case VERIFY_TEST:
		res = "Test"
	case VERIFY_ANALYSIS:
		res = "Analysis"
	case VERIFY_INSPECTION:
		res = "Inspection"
	case VERIFY_DEMONSTRATION:
		res = "Demonstration"
	}
	return
}

func (verificationmethod *VerificationMethod) FromString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "Test":
		*verificationmethod = VERIFY_TEST
		return
	case "Analysis":
		*verificationmethod = VERIFY_ANALYSIS
		return
	case "Inspection":
		*verificationmethod = VERIFY_INSPECTION
		return
	case "Demonstration":
		*verificationmethod = VERIFY_DEMONSTRATION
		return
	default:
		return errUnkownEnum
	}
}

func (verificationmethod *VerificationMethod) FromCodeString(input string) (err error) {

	switch input {
	// insertion code per enum code
	case "VERIFY_TEST":
		*verificationmethod = VERIFY_TEST
	case "VERIFY_ANALYSIS":
		*verificationmethod = VERIFY_ANALYSIS
	case "VERIFY_INSPECTION":
		*verificationmethod = VERIFY_INSPECTION
	case "VERIFY_DEMONSTRATION":
		*verificationmethod = VERIFY_DEMONSTRATION
	default:
		err = errUnkownEnum
	}
	return
}

func (verificationmethod *VerificationMethod) ToCodeString() (res string) {

	switch *verificationmethod {
	// insertion code per enum code
	case VERIFY_TEST:
		res = "VERIFY_TEST"
	case VERIFY_ANALYSIS:
		res = "VERIFY_ANALYSIS"
	case VERIFY_INSPECTION:
		res = "VERIFY_INSPECTION"
	case VERIFY_DEMONSTRATION:
		res = "VERIFY_DEMONSTRATION"
	}
	return
}

func (verificationmethod VerificationMethod) Codes() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "VERIFY_TEST")
	res = append(res, "VERIFY_ANALYSIS")
	res = append(res, "VERIFY_INSPECTION")
	res = append(res, "VERIFY_DEMONSTRATION")

	return
}

func (verificationmethod VerificationMethod) CodeValues() (res []string) {

	res = make([]string, 0)

	// insertion code per enum code
	res = append(res, "Test")
	res = append(res, "Analysis")
	res = append(res, "Inspection")
	res = append(res, "Demonstration")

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
	int
	Codes() []string
	CodeValues() []int
}

type GongEnumIntPointer interface {
	//insertion point for pointers to enum int types
	FromCodeString(input string) (err error)
}

type PointerToGongstructEnumIntField = GongEnumIntPointer

// Last line of the template

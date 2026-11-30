package models

import (
	reqif "github.com/fullstack-lang/gong/dsm/reqif/go/models"
)

type VerificationMethod string

const (
	VERIFY_TEST          VerificationMethod = "Test"
	VERIFY_ANALYSIS      VerificationMethod = "Analysis"
	VERIFY_INSPECTION    VerificationMethod = "Inspection"
	VERIFY_DEMONSTRATION VerificationMethod = "Demonstration"
)

// ArchitecturalAllocation allocates a ReqIF SpecObject requirement to an architectural subsystem.
// It satisfies reqif.IF_to_allocation via Gong's generated GetName() method without reqif importing trace.
//
// gong:export
type ArchitecturalAllocation struct {
	Name string

	Subsystem   string
	Rationale   string
	Requirement *reqif.SpecObject
}

// VerificationCase links V&V test/analysis procedures to one or more ReqIF SpecObjects.
// It satisfies reqif.IF_to_verification without reqif importing trace.
//
// gong:export
type VerificationCase struct {
	Name string

	Method    VerificationMethod
	Procedure string

	VerifiedRequirements []*reqif.SpecObject
}

func (v *VerificationCase) GetVerificationMethod() string {
	return string(v.Method)
}

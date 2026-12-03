package models

import (
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
)

type VerificationMethod string

const (
	VERIFY_TEST          VerificationMethod = "Test"
	VERIFY_ANALYSIS      VerificationMethod = "Analysis"
	VERIFY_INSPECTION    VerificationMethod = "Inspection"
	VERIFY_DEMONSTRATION VerificationMethod = "Demonstration"
)

// ArchitecturalAllocation allocates a Req SpecObject requirement to an architectural subsystem.
// It satisfies req.IF_to_allocation via Gong's generated GetName() method without req importing trace.
//
// gong:export
type ArchitecturalAllocation struct {
	//gong:text
	Name string

	Subsystem   string
	Rationale   string
	Requirement *req.SpecObject
}

// VerificationCase links V&V test/analysis procedures to one or more Req SpecObjects.
// It satisfies req.IF_to_verification without req importing trace.
//
// gong:export
type VerificationCase struct {
	//gong:text
	Name string

	Method    VerificationMethod
	Procedure string

	VerifiedRequirements []*req.SpecObject
}

func (v *VerificationCase) GetVerificationMethod() string {
	return string(v.Method)
}

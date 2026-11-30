// generated code - do not edit
package models

import "time"

// to avoid compile error if no time field is present
var _ = time.Hour

// insertion point
type ArchitecturalAllocation_WOP struct {
	// insertion point

	Name string

	Subsystem string

	Rationale string
}

func (from *ArchitecturalAllocation) GongCopyBasicFields(to *ArchitecturalAllocation) {
	// insertion point
	*to = *from
}

type VerificationCase_WOP struct {
	// insertion point

	Name string

	Method VerificationMethod

	Procedure string
}

func (from *VerificationCase) GongCopyBasicFields(to *VerificationCase) {
	// insertion point
	*to = *from
}

// end of insertion point

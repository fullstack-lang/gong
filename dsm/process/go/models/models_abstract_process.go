package models

type Process struct {
	//gong:text
	Name string

	//gong:text width:300 height:300
	Description string

	LibraryAbstractFields
	AbstractTypeFields

	// SVG is a raw <svg>...</svg> string rendering an icon representing the process.
	//gong:text gong:width 600 gong:height 300
	SVG string

	// IsSVG48x48 renders the SVG icon at 48x48 instead of the default compact size in diagrams.
	IsSVG48x48 bool

	parentProcess *Process

	DiagramProcesss                   []*DiagramProcess
	DiagramProcessWhoseNodeIsExpanded []*DiagramProcess

	IsSubProcessNodeExpanded bool
	SubProcesses             []*Process

	Participants                   []*Participant
	ParticipantWhoseNodeIsExpanded []*Participant

	DataFlows               []*DataFlow
	IsDataFlowsNodeExpanded bool

	ExternalParticipants                   []*ExternalParticipant
	ExternalParticipantWhoseNodeIsExpanded []*ExternalParticipant
}

var _ AbstractType = (*Process)(nil)

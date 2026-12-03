package models

import (
	"time"
)

type Diagram struct {
	//gong:text
	Name           string
	IsChecked      bool
	IsExpanded     bool
	IsEditable_    bool
	isInRenameMode bool

	IsStatesNodeExpanded bool

	State_Shapes              []*StateShape
	StatesWhoseNodeIsExpanded []*State

	Transition_Shapes []*Transition_Shape

	Note_Shapes      []*NoteShape
	NoteState_Shapes []*NoteStateShape

	ShowRoles    bool
	ShowMessages bool
}

func (d *Diagram) IsEditable() bool {
	return d.IsEditable_
}

func (d *Diagram) GetIsChecked() bool {
	return d.IsChecked
}

func (d *Diagram) SetIsChecked(v bool) {
	d.IsChecked = v
}

func (d *Diagram) GetShowRoles() bool {
	return d.ShowRoles
}

func (d *Diagram) SetShowRoles(v bool) {
	d.ShowRoles = v
}

func (d *Diagram) GetShowMessages() bool {
	return d.ShowMessages
}

func (d *Diagram) SetShowMessages(v bool) {
	d.ShowMessages = v
}

type Message struct {
	Name       string
	IsSelected bool

	MessageType *MessageType

	OriginTransition *Transition
}

type MessageType struct {
	//gong:text
	Name string

	//gong:text
	//gong:width 600 gong:height 300
	Description string

	isInRenameMode bool
}

type Object struct {
	Name       string
	State      *State
	IsSelected bool
	Rank       int

	DOF time.Time

	Messages []*Message
}

type Role struct {
	//gong:text
	Name string

	// "U" for Unit, "S" for supervisor
	Acronym string

	// Role that inherit the access right of this Role
	RolesWithSamePermissions []*Role

	isInRenameMode bool
}

type State struct {
	//gong:text width:300 height:300
	Name string

	IsEndState     bool
	IsDecisionNode bool

	// When there are SubStates, the State is composite
	SubStates []*State

	Entry      *Action
	Activities []*Activities
	Exit       *Action

	Parent *State

	IsFictious bool

	// nodes can be edited
	isInRenameMode bool

	// Diagrams where a state is present is exported
	// in the XL file
	Diagrams []*Diagram

	Notes []*Note
}

func (state *State) IsComposite() bool {
	return len(state.SubStates) > 0
}

// Activities action
type Activities struct {
	//gong:text
	Name        string
	Criticality Criticality
}

type Criticality string

const (
	CriticalityCritical Criticality = "Critical"
	CriticalityDefault  Criticality = "Default"
)

type Action struct {
	//gong:text
	Name        string
	Criticality Criticality
}

type StateMachine struct {
	//gong:text width:300 height:300
	Name string

	InitialState *State

	States   []*State
	Diagrams []*Diagram

	IsWithTransitionNameAutonamticalyGenerated bool

	LibraryAbstractFields
	AbstractTypeFields
}

var _ AbstractType = (*StateMachine)(nil)

// Note brings information to a diagram
type Note struct {
	//gong:text width:300 height:300
	Name string

	AbstractTypeFields

	State *State
}

// Transition decribes authorized between states
type Transition struct {
	//gong:text gong:width 600
	Name string

	//gong:width 600
	Start *State

	//gong:width 600
	End *State

	// For Role Base Access Control
	RolesWithPermissions []*Role

	GeneratedMessages []*MessageType

	Guard *Guard

	// Diagrams where the transition is present
	// it goes against the normalization principle but
	// it is needed in the XL export
	Diagrams []*Diagram

	isInRenameMode bool

	IsExpanded             bool
	IsRolesNodeExpanded    bool
	IsMessagesNodeExpanded bool
}

type Guard struct {
	//gong:text
	Name string
}

func (transition *Transition) performTransition(stage *Stage) {

	objectSet := *stage.GetInstancesSet[*Object]()
	for object := range objectSet {
		if object.IsSelected {

			object.State = transition.End

			var messageTypeGenere *MessageType
			for _, messageTypeGenere_ := range transition.GeneratedMessages {
				messageTypeGenere = messageTypeGenere_
			}

			if messageTypeGenere != nil {
				message := new(Message).Stage(stage)

				message.Name = time.Now().Format("15:04:05") + " " + transition.Name + " -> " + messageTypeGenere.Name
				message.MessageType = messageTypeGenere
				message.OriginTransition = transition
				object.Messages = append(object.Messages, message)

				// set new message to selected
				for message_ := range *stage.GetInstancesSet[*Message]() {
					message_.IsSelected = false
				}
				message.IsSelected = true
			}

			stage.Commit()
		}
	}
}

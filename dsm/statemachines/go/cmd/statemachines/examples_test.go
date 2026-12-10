package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fullstack-lang/gong/dsm/statemachines/go/level1stack"
	"github.com/fullstack-lang/gong/dsm/statemachines/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

var expectedStatemachineExamples = []string{
	"atc_cpdlc_clearance.go",
	"flight_autopilot_modes.go",
	"simple_badge_door_lock.go",
	"simple_traffic_lights.go",
	"tcp_connection_rfc9293.go",
}

type smBuilder struct {
	stage   *models.Stage
	stager  *models.Stager
	rootLib *models.Library
}

func newSMBuilder(t *testing.T, stackName, libName string) (*level1stack.Level1Stack, *smBuilder) {
	t.Helper()
	stack := level1stack.NewLevel1StackDelta(stackName, "", "", true, false, false, true)
	stager := models.NewStager(stack.R, stack.Stage, stack.Probe, "")
	root := stager.GetRootLibrary()
	root.Name = libName
	root.NbPixPerCharacter = 8.0
	root.IsRootLibrary = true
	root.IsExpanded = true
	root.IsExpandedTmp = true
	root.IsStateMachinesNodeExpanded = true
	root.IsRolesNodeExpanded = true
	root.IsMessageTypesNodeExpanded = true
	return stack, &smBuilder{
		stage:   stack.Stage,
		stager:  stager,
		rootLib: root,
	}
}

func (b *smBuilder) addRole(name, acronym string) *models.Role {
	r := (&models.Role{
		Name:    name,
		Acronym: acronym,
	}).Stage(b.stage)
	b.rootLib.Roles = append(b.rootLib.Roles, r)
	return r
}

func (b *smBuilder) addMessage(name, desc string) *models.MessageType {
	m := (&models.MessageType{
		Name:        name,
		Description: desc,
	}).Stage(b.stage)
	b.rootLib.MessageTypes = append(b.rootLib.MessageTypes, m)
	return m
}

func (b *smBuilder) addStateMachine(name, diagName string, isChecked, showRoles, showMessages bool) (*models.StateMachine, *models.Diagram) {
	sm := (&models.StateMachine{
		Name:       name,
		IsExpanded: true,
	}).Stage(b.stage)
	diag := (&models.Diagram{
		Name:                 diagName,
		IsChecked:            isChecked,
		IsExpanded:           true,
		IsEditable_:          true,
		IsStatesNodeExpanded: true,
		ShowRoles:            showRoles,
		ShowMessages:         showMessages,
	}).Stage(b.stage)
	sm.Diagrams = append(sm.Diagrams, diag)
	b.rootLib.RootStateMachines = append(b.rootLib.RootStateMachines, sm)
	b.rootLib.StateMachinesWhoseNodeIsExpanded = append(b.rootLib.StateMachinesWhoseNodeIsExpanded, sm)
	return sm, diag
}

func (b *smBuilder) addStartState(sm *models.StateMachine, diag *models.Diagram, name string, x, y, w float64) (*models.State, *models.StateShape) {
	st := (&models.State{
		Name: name,
	}).Stage(b.stage)
	sm.InitialState = st
	sm.States = append(sm.States, st)
	ss := (&models.StateShape{
		Name:  st.Name,
		State: st,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: 20,
		},
	}).Stage(b.stage)
	diag.State_Shapes = append(diag.State_Shapes, ss)
	return st, ss
}

func (b *smBuilder) addEndState(sm *models.StateMachine, diag *models.Diagram, name string, x, y, w float64) (*models.State, *models.StateShape) {
	st := (&models.State{
		Name:       name,
		IsEndState: true,
	}).Stage(b.stage)
	sm.States = append(sm.States, st)
	ss := (&models.StateShape{
		Name:  st.Name,
		State: st,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: 36,
		},
	}).Stage(b.stage)
	diag.State_Shapes = append(diag.State_Shapes, ss)
	return st, ss
}

func (b *smBuilder) addDecisionState(sm *models.StateMachine, diag *models.Diagram, name string, x, y, w float64) (*models.State, *models.StateShape) {
	st := (&models.State{
		Name:           name,
		IsDecisionNode: true,
	}).Stage(b.stage)
	sm.States = append(sm.States, st)
	ss := (&models.StateShape{
		Name:  st.Name,
		State: st,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: 50,
		},
	}).Stage(b.stage)
	diag.State_Shapes = append(diag.State_Shapes, ss)
	return st, ss
}

func (b *smBuilder) addStyledState(
	sm *models.StateMachine,
	diag *models.Diagram,
	parent *models.State,
	name string,
	entryName string,
	entryCrit models.Criticality,
	doNames []string,
	doCrit models.Criticality,
	x, y, w, h float64,
	fillColor, strokeColor string,
) (*models.State, *models.StateShape) {
	st := (&models.State{
		Name:   name,
		Parent: parent,
	}).Stage(b.stage)
	if entryName != "" {
		st.Entry = (&models.Action{
			Name:        entryName,
			Criticality: entryCrit,
		}).Stage(b.stage)
	}
	for _, d := range doNames {
		st.Activities = append(st.Activities, (&models.Activities{
			Name:        d,
			Criticality: doCrit,
		}).Stage(b.stage))
	}
	if parent != nil {
		parent.SubStates = append(parent.SubStates, st)
	}
	sm.States = append(sm.States, st)

	rs := models.RectShape{
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	}
	if fillColor != "" {
		rs.IsPresentationOverridden = true
		rs.Color = fillColor
		rs.FillOpacity = 1.0
		rs.Stroke = strokeColor
		rs.StrokeWidth = 2.0
		rs.StrokeOpacity = 1.0
		rs.RX = 15.0
	}
	ss := (&models.StateShape{
		Name:      st.Name,
		State:     st,
		RectShape: rs,
	}).Stage(b.stage)
	diag.State_Shapes = append(diag.State_Shapes, ss)
	return st, ss
}

func (b *smBuilder) addTransition(
	diag *models.Diagram,
	name string,
	start, end *models.State,
	guardName string,
	roles []*models.Role,
	msgs []*models.MessageType,
	startOrient, endOrient models.OrientationType,
	startRatio, endRatio, cornerOffset float64,
) *models.Transition {
	tr := (&models.Transition{
		Name:                 name,
		Start:                start,
		End:                  end,
		RolesWithPermissions: roles,
		GeneratedMessages:    msgs,
	}).Stage(b.stage)
	if guardName != "" {
		tr.Guard = (&models.Guard{Name: guardName}).Stage(b.stage)
	}
	ts := (&models.Transition_Shape{
		Name:       start.Name + " to " + end.Name,
		Transition: tr,
		LinkShape: models.LinkShape{
			StartOrientation:  startOrient,
			EndOrientation:    endOrient,
			StartRatio:        startRatio,
			EndRatio:          endRatio,
			CornerOffsetRatio: cornerOffset,
		},
	}).Stage(b.stage)
	diag.Transition_Shapes = append(diag.Transition_Shapes, ts)
	return tr
}

func (b *smBuilder) addNote(
	diag *models.Diagram,
	state *models.State,
	text string,
	x, y, w, h float64,
) *models.Note {
	note := (&models.Note{
		Name:  text,
		State: state,
	}).Stage(b.stage)
	state.Notes = append(state.Notes, note)
	ns := (&models.NoteShape{
		Name: note.Name + "-" + diag.Name,
		Note: note,
		RectShape: models.RectShape{
			X:      x,
			Y:      y,
			Width:  w,
			Height: h,
		},
	}).Stage(b.stage)
	diag.Note_Shapes = append(diag.Note_Shapes, ns)

	nss := (&models.NoteStateShape{
		Name:  note.Name + "-" + state.Name,
		Note:  note,
		State: state,
		LinkShape: models.LinkShape{
			StartOrientation:  models.ORIENTATION_HORIZONTAL,
			EndOrientation:    models.ORIENTATION_HORIZONTAL,
			StartRatio:        0.5,
			EndRatio:          0.5,
			CornerOffsetRatio: 0.5,
		},
	}).Stage(b.stage)
	diag.NoteState_Shapes = append(diag.NoteState_Shapes, nss)
	return note
}

func (b *smBuilder) addSimObject(name string, state *models.State) {
	_ = (&models.Object{
		Name:       name,
		State:      state,
		IsSelected: false,
		Rank:       1,
		DOF:        time.Date(2026, 6, 15, 9, 0, 0, 0, time.UTC),
	}).Stage(b.stage)
}

func finalizeAndSaveSM(t *testing.T, stack *level1stack.Level1Stack, filename string) {
	t.Helper()
	stack.Stage.Commit()
	stack.Stage.Squash()
	stack.Stage.MarshallFile("data/"+filename, "main")
}

// -----------------------------------------------------------------------------
// 1. Simple 1: UK vs FR Traffic Light Controller
// -----------------------------------------------------------------------------
func buildSimpleTrafficLights(t *testing.T) *level1stack.Level1Stack {
	t.Helper()
	stack, b := newSMBuilder(t, "gen_simple_traffic_lights", "UK vs FR Traffic Light Controllers")

	roleTimer := b.addRole("Phase Timer", "TMR")
	roleTech := b.addRole("Maintenance Technician", "TECH")
	msgPhase := b.addMessage("UTC_PhaseHeartbeat", "Intersection phase change telemetry transmitted to Urban Traffic Control.")
	msgRepair := b.addMessage("LampRepairCleared", "Technician lamp-loop check and fault clearance report.")

	// State Machine 1: UK Traffic Light Sequence (Active Checked Diagram)
	smUK, diagUK := b.addStateMachine(
		"UK Traffic Light Controller",
		"1. UK Sequence (Red -> Red+Amber -> Green -> Amber)",
		true, true, true,
	)

	stInitUK, _ := b.addStartState(smUK, diagUK, "Power On", 170, 30, 110)

	// Composite parent added BEFORE its substates for clean background Z-order
	stNormalUK, _ := b.addStyledState(
		smUK, diagUK, nil,
		"UK Normal Cycle",
		"RunLampCurrentSelfTest", models.CriticalityDefault,
		nil, models.CriticalityDefault,
		60, 95, 450, 680,
		"#F8FAFC", "#64748B",
	)

	stRedUK, _ := b.addStyledState(
		smUK, diagUK, stNormalUK,
		"Red",
		"", models.CriticalityDefault,
		[]string{"HoldStopSignal"}, models.CriticalityDefault,
		155, 170, 260, 100,
		"#FFEBEE", "#C62828",
	)
	stRedAmberUK, _ := b.addStyledState(
		smUK, diagUK, stNormalUK,
		"Red + Amber",
		"", models.CriticalityDefault,
		[]string{"PrepareToProceed"}, models.CriticalityDefault,
		155, 315, 260, 100,
		"#FFF3E0", "#EF6C00",
	)
	stGreenUK, _ := b.addStyledState(
		smUK, diagUK, stNormalUK,
		"Green",
		"", models.CriticalityDefault,
		[]string{"ProceedThroughJunction"}, models.CriticalityDefault,
		155, 460, 260, 100,
		"#E8F5E9", "#2E7D32",
	)
	stAmberUK, _ := b.addStyledState(
		smUK, diagUK, stNormalUK,
		"Amber",
		"", models.CriticalityDefault,
		[]string{"ClearIntersection"}, models.CriticalityDefault,
		155, 605, 260, 100,
		"#FFFDE7", "#F9A825",
	)

	stFaultUK, _ := b.addStyledState(
		smUK, diagUK, nil,
		"Flashing Amber Hazard",
		"LatchFaultRelay", models.CriticalityCritical,
		[]string{"FlashAmber4Hz"}, models.CriticalityCritical,
		610, 315, 270, 115,
		"#FFF8E1", "#F57F17",
	)
	stOffUK, _ := b.addEndState(smUK, diagUK, "Cabinet Powered Off", 640, 560, 210)

	b.addTransition(diagUK, "Boot", stInitUK, stRedUK, "SelfTestOK", []*models.Role{roleTech}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.8)
	b.addTransition(diagUK, "T_Red", stRedUK, stRedAmberUK, "t == 30s", []*models.Role{roleTimer}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.22)
	b.addTransition(diagUK, "T_Prep", stRedAmberUK, stGreenUK, "t == 2s", []*models.Role{roleTimer}, []*models.MessageType{msgPhase},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.22)
	b.addTransition(diagUK, "T_Green", stGreenUK, stAmberUK, "t == 25s", []*models.Role{roleTimer}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.22)
	// Return Amber -> Red along clean inner-left lane (X = 105)
	b.addTransition(diagUK, "T_Amber", stAmberUK, stRedUK, "t == 3s", []*models.Role{roleTimer}, []*models.MessageType{msgPhase},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, -0.20)
	b.addTransition(diagUK, "LampFailure", stNormalUK, stFaultUK, "RedBulbOpenCircuit", nil, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.42, 0.5, 1.11)
	b.addTransition(diagUK, "ClearFault", stFaultUK, stRedUK, "LampReplaced", []*models.Role{roleTech}, []*models.MessageType{msgRepair},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.35, -0.82)
	b.addTransition(diagUK, "IsolatePower", stFaultUK, stOffUK, "BreakerOff", []*models.Role{roleTech}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.65, 0.91, 1.55)

	b.addNote(diagUK, stRedAmberUK,
		"UK Highway Code Pre-Green Phase:\nRed + Amber illuminates together for 2s before Green, alerting drivers to release the handbrake. French signals omit this state and switch directly from Red to Green.",
		950, 275, 420, 125)
	b.addNote(diagUK, stFaultUK,
		"Fail-Safe Hazard Fallback:\nIf current monitoring detects a blown Red LED array, the controller drops out of normal cycling into 4 Hz flashing amber.",
		950, 445, 420, 110)

	b.addSimObject("Camden High St Junction", stRedUK)

	// State Machine 2: French Traffic Light Sequence (Secondary Diagram for side-by-side comparison)
	smFR, diagFR := b.addStateMachine(
		"FR Traffic Light Controller",
		"2. FR Sequence (Feu Rouge -> Feu Vert -> Feu Orange)",
		false, true, true,
	)
	stInitFR, _ := b.addStartState(smFR, diagFR, "Mise Sous Tension", 150, 30, 155)
	stNormalFR, _ := b.addStyledState(
		smFR, diagFR, nil,
		"Cycle Tricolore FR",
		"ControleLampes", models.CriticalityDefault,
		nil, models.CriticalityDefault,
		60, 95, 450, 540,
		"#F8FAFC", "#64748B",
	)
	stRedFR, _ := b.addStyledState(
		smFR, diagFR, stNormalFR,
		"Feu Rouge",
		"", models.CriticalityDefault,
		[]string{"ArretObligatoire"}, models.CriticalityDefault,
		155, 170, 260, 100,
		"#FFEBEE", "#C62828",
	)
	stGreenFR, _ := b.addStyledState(
		smFR, diagFR, stNormalFR,
		"Feu Vert",
		"", models.CriticalityDefault,
		[]string{"PassageAutorise"}, models.CriticalityDefault,
		155, 320, 260, 100,
		"#E8F5E9", "#2E7D32",
	)
	stAmberFR, _ := b.addStyledState(
		smFR, diagFR, stNormalFR,
		"Feu Orange",
		"", models.CriticalityDefault,
		[]string{"DegagementCarrefour"}, models.CriticalityDefault,
		155, 470, 260, 100,
		"#FFFDE7", "#F9A825",
	)
	stFaultFR, _ := b.addStyledState(
		smFR, diagFR, nil,
		"Orange Clignotant",
		"", models.CriticalityCritical,
		[]string{"PrioriteADroite"}, models.CriticalityCritical,
		610, 295, 260, 105,
		"#FFF8E1", "#F57F17",
	)
	stOffFR, _ := b.addEndState(smFR, diagFR, "Hors Service", 650, 495, 175)

	b.addTransition(diagFR, "Init", stInitFR, stRedFR, "AutoTestOK", []*models.Role{roleTech}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.8)
	b.addTransition(diagFR, "T_Rouge", stRedFR, stGreenFR, "t == 32s", []*models.Role{roleTimer}, []*models.MessageType{msgPhase},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.25)
	b.addTransition(diagFR, "T_Vert", stGreenFR, stAmberFR, "t == 25s", []*models.Role{roleTimer}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.25)
	b.addTransition(diagFR, "T_Orange", stAmberFR, stRedFR, "t == 3s", []*models.Role{roleTimer}, []*models.MessageType{msgPhase},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, -0.20)
	b.addTransition(diagFR, "DefautLampe", stNormalFR, stFaultFR, "DefautBoucle", nil, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.45, 0.5, 1.11)
	b.addTransition(diagFR, "Reprise", stFaultFR, stRedFR, "Acquittement", []*models.Role{roleTech}, []*models.MessageType{msgRepair},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.35, -0.75)
	b.addTransition(diagFR, "Coupure", stFaultFR, stOffFR, "DisjoncteurOff", []*models.Role{roleTech}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.65, 0.90, 1.5)

	b.addNote(diagFR, stGreenFR,
		"Code de la Route (France):\nDirect transition from Feu Rouge (32s) to Feu Vert (25s) with no intermediate Red+Amber state.",
		940, 290, 400, 105)

	return stack
}

// -----------------------------------------------------------------------------
// 2. Simple 2: Smart Security Door & Access Controller
// -----------------------------------------------------------------------------
func buildSimpleBadgeDoorLock(t *testing.T) *level1stack.Level1Stack {
	t.Helper()
	stack, b := newSMBuilder(t, "gen_simple_badge_door_lock", "Smart Security Door & Access Control")

	roleReader := b.addRole("BadgeReader", "RDR")
	roleCtrl := b.addRole("Controller", "CTRL")
	roleSec := b.addRole("SecuritySupervisor", "SEC")

	msgAccess := b.addMessage("AccessGrantedAudit", "Signed credential unlock event logged to Physical Access Control Server.")
	msgWarn := b.addMessage("HeldOpenWarningTone", "Local piezo buzzer alert warning occupant to close the security door.")
	msgTamper := b.addMessage("SOC_IntrusionTamperAlarm", "Priority-1 forced-entry or propped-door alarm sent to Security Operations Center.")

	sm, diag := b.addStateMachine(
		"Smart Security Door & Access Controller",
		"Smart Badge Door Access, Held-Open & Tamper Lifecycle",
		true, true, true,
	)

	stInit, _ := b.addStartState(sm, diag, "Boot", 195, 30, 85)
	stLocked, _ := b.addStyledState(
		sm, diag, nil,
		"Locked",
		"EngageStrikeSolenoid", models.CriticalityDefault,
		[]string{"PollNFCBadgeReader"}, models.CriticalityDefault,
		110, 115, 270, 110,
		"#E8EAF6", "#3949AB",
	)
	stCheck, _ := b.addDecisionState(sm, diag, "Badge Check", 485, 145, 180)
	stUnlocked, _ := b.addStyledState(
		sm, diag, nil,
		"Unlocked",
		"ReleaseStrikeSolenoid", models.CriticalityDefault,
		[]string{"RunRelockDeadman5s"}, models.CriticalityDefault,
		775, 115, 270, 110,
		"#E8F5E9", "#2E7D32",
	)
	stOpen, _ := b.addStyledState(
		sm, diag, nil,
		"Door Open",
		"StopDeadmanTimer", models.CriticalityDefault,
		[]string{"MonitorDoorReedSensor"}, models.CriticalityDefault,
		775, 330, 270, 110,
		"#E3F2FD", "#1565C0",
	)
	stHeldWarn, _ := b.addStyledState(
		sm, diag, nil,
		"Held-Open Warning",
		"SoundLocalPiezoBuzzer", models.CriticalityDefault,
		[]string{"RunProppedEscalation30s"}, models.CriticalityDefault,
		775, 545, 270, 110,
		"#FFF8E1", "#F57F17",
	)
	stTamper, _ := b.addStyledState(
		sm, diag, nil,
		"Tamper Alarm",
		"LatchSirenAndStrobe", models.CriticalityCritical,
		[]string{"StreamDoorCameraToSOC"}, models.CriticalityCritical,
		110, 545, 270, 115,
		"#FFEBEE", "#C62828",
	)
	stLockdown, _ := b.addEndState(sm, diag, "Facility Lockdown", 155, 745, 195)

	b.addTransition(diag, "PowerOn", stInit, stLocked, "SelfTestOK", []*models.Role{roleCtrl}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.63, 2.0)
	b.addTransition(diag, "PresentBadge", stLocked, stCheck, "RF_FieldDetected", []*models.Role{roleReader}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.18)
	b.addTransition(diag, "Grant", stCheck, stUnlocked, "ValidBadge", []*models.Role{roleCtrl}, []*models.MessageType{msgAccess},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.30)
	b.addTransition(diag, "Deny", stCheck, stLocked, "!ValidBadge", []*models.Role{roleCtrl}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.86, 0.72, -1.10)
	b.addTransition(diag, "AutoRelock", stUnlocked, stLocked, "Timeout == 5s && !DoorSensor", []*models.Role{roleCtrl}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.25, 0.78, 1.45)
	b.addTransition(diag, "OpenDoor", stUnlocked, stOpen, "DoorSensor == OPEN", []*models.Role{roleCtrl}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.65, 0.65, 1.48)
	b.addTransition(diag, "DoorLatched", stOpen, stLocked, "DoorSensor == CLOSED", []*models.Role{roleCtrl}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_VERTICAL, 0.45, 0.55, 0.5)
	b.addTransition(diag, "HeldTooLong", stOpen, stHeldWarn, "Timeout > 15s", []*models.Role{roleCtrl}, []*models.MessageType{msgWarn},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.65, 0.65, 1.48)
	b.addTransition(diag, "ClosedOnWarn", stHeldWarn, stLocked, "DoorSensor == CLOSED", []*models.Role{roleCtrl}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_VERTICAL, 0.25, 0.42, 0.5)
	b.addTransition(diag, "ProppedBreach", stHeldWarn, stTamper, "Timeout > 45s", []*models.Role{roleCtrl}, []*models.MessageType{msgTamper},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.65, 0.65, -0.72)
	b.addTransition(diag, "ForcedOpen", stLocked, stTamper, "DoorSensor == OPEN", []*models.Role{roleCtrl}, []*models.MessageType{msgTamper},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.22, 0.22, 2.5)
	b.addTransition(diag, "ClearTamper", stTamper, stLocked, "SupervisorBadge && DoorClosed", []*models.Role{roleSec}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, -0.25)
	b.addTransition(diag, "DeadboltIsolate", stTamper, stLockdown, "EmergencyLockdownCmd", []*models.Role{roleSec}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.65, 0.90, 1.40)

	b.addNote(diag, stUnlocked,
		"Anti-Tailgate & Deadman Relock:\nStrike solenoid unlocks for at most 5s. If the reed switch never opens, the controller relocks automatically without recording room entry.",
		1125, 115, 410, 115)
	b.addNote(diag, stHeldWarn,
		"Two-Stage Ajar Escalation:\nAt 15s open, a local piezo tone prompts closure; at 45s open (or instant forced door opening while Locked), a SOC tamper alarm latches.",
		1125, 535, 410, 120)

	b.addSimObject("Server Room Vault Door B2", stLocked)
	return stack
}

// -----------------------------------------------------------------------------
// 3. Complex 1: RFC 9293 TCP Connection State Machine
// -----------------------------------------------------------------------------
func buildTCPConnectionRFC9293(t *testing.T) *level1stack.Level1Stack {
	t.Helper()
	stack, b := newSMBuilder(t, "gen_tcp_connection_rfc9293", "RFC 9293 TCP Connection State Machine")

	roleClient := b.addRole("ClientApplication", "CLI")
	roleServer := b.addRole("ServerApplication", "SRV")
	roleTCP := b.addRole("KernelTCPStack", "TCP")

	msgSYN := b.addMessage("SYN", "TCP Synchronize sequence numbers control segment (CTL=SYN).")
	msgSYNACK := b.addMessage("SYN-ACK", "TCP Synchronize-Acknowledge three-way handshake segment (CTL=SYN,ACK).")
	msgACK := b.addMessage("ACK", "TCP Acknowledgement control segment confirming peer sequence number.")
	msgFIN := b.addMessage("FIN", "TCP Finish segment indicating sender has no more application octets.")
	msgRST := b.addMessage("RST", "TCP Reset segment aborting half-open or invalid connection immediately.")

	sm, diag := b.addStateMachine(
		"RFC 9293 TCP Protocol State Machine",
		"RFC 9293 TCP Connection Lifecycle & Teardown",
		true, true, true,
	)

	// Clean 3-column x 5-row RFC 9293 grid (Col X = 110, 540, 970; Width = 260)
	stInit, _ := b.addStartState(sm, diag, "Socket Alloc", 605, 25, 115)

	stClosed, _ := b.addStyledState(
		sm, diag, nil,
		"CLOSED",
		"ReleaseTCB", models.CriticalityDefault,
		nil, models.CriticalityDefault,
		540, 95, 260, 88,
		"#ECEFF1", "#455A64",
	)
	stListen, _ := b.addStyledState(
		sm, diag, nil,
		"LISTEN",
		"", models.CriticalityDefault,
		[]string{"AwaitIncomingSYN"}, models.CriticalityDefault,
		110, 265, 260, 92,
		"#E8EAF6", "#3949AB",
	)
	stSynSent, _ := b.addStyledState(
		sm, diag, nil,
		"SYN_SENT",
		"", models.CriticalityDefault,
		[]string{"AwaitSYN_ACK"}, models.CriticalityDefault,
		970, 265, 260, 92,
		"#E3F2FD", "#1565C0",
	)
	stSynRcvd, _ := b.addStyledState(
		sm, diag, nil,
		"SYN_RCVD",
		"", models.CriticalityDefault,
		[]string{"AwaitHandshakeACK"}, models.CriticalityDefault,
		110, 445, 260, 92,
		"#E8EAF6", "#3949AB",
	)
	stEstablished, _ := b.addStyledState(
		sm, diag, nil,
		"ESTABLISHED",
		"InitCongestionWindow", models.CriticalityDefault,
		[]string{"FullDuplexStreamIO"}, models.CriticalityDefault,
		540, 440, 260, 108,
		"#E8F5E9", "#2E7D32",
	)
	stFinWait1, _ := b.addStyledState(
		sm, diag, nil,
		"FIN_WAIT_1",
		"", models.CriticalityDefault,
		[]string{"AwaitPeerACKOrFIN"}, models.CriticalityDefault,
		110, 640, 260, 92,
		"#FFF8E1", "#F57F17",
	)
	stClosing, _ := b.addStyledState(
		sm, diag, nil,
		"CLOSING",
		"", models.CriticalityDefault,
		[]string{"AwaitSimultaneousACK"}, models.CriticalityDefault,
		540, 640, 260, 92,
		"#FFF3E0", "#EF6C00",
	)
	stCloseWait, _ := b.addStyledState(
		sm, diag, nil,
		"CLOSE_WAIT",
		"", models.CriticalityDefault,
		[]string{"DeliverEOFToApp"}, models.CriticalityDefault,
		970, 640, 260, 92,
		"#F3E5F5", "#6A1B9A",
	)
	stFinWait2, _ := b.addStyledState(
		sm, diag, nil,
		"FIN_WAIT_2",
		"", models.CriticalityDefault,
		[]string{"HalfClosedReadPeerStream"}, models.CriticalityDefault,
		110, 825, 260, 92,
		"#FFF8E1", "#F57F17",
	)
	stTimeWait, _ := b.addStyledState(
		sm, diag, nil,
		"TIME_WAIT",
		"Start2MSLTimer", models.CriticalityDefault,
		[]string{"DiscardLateDuplicates"}, models.CriticalityDefault,
		540, 825, 260, 102,
		"#E0F2F1", "#00695C",
	)
	stLastAck, _ := b.addStyledState(
		sm, diag, nil,
		"LAST_ACK",
		"", models.CriticalityDefault,
		[]string{"AwaitFinalCloseACK"}, models.CriticalityDefault,
		970, 825, 260, 92,
		"#F3E5F5", "#6A1B9A",
	)

	// Connection Opening & Three-Way Handshake
	b.addTransition(diag, "InitTCB", stInit, stClosed, "", []*models.Role{roleTCP}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.5, 1.75)
	b.addTransition(diag, "PassiveOpen", stClosed, stListen, "bind && listen", []*models.Role{roleServer}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 0.5)
	b.addTransition(diag, "ActiveOpen", stClosed, stSynSent, "connect", []*models.Role{roleClient}, []*models.MessageType{msgSYN},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 0.5)
	b.addTransition(diag, "RcvSYN", stListen, stSynRcvd, "SEG.SYN", []*models.Role{roleTCP}, []*models.MessageType{msgSYNACK},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.45)
	b.addTransition(diag, "SimulSYN", stSynSent, stSynRcvd, "SEG.SYN && !SEG.ACK", []*models.Role{roleTCP}, []*models.MessageType{msgSYNACK},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.25, 0.80, 1.42)
	b.addTransition(diag, "RcvSYN_ACK", stSynSent, stEstablished, "SEG.SYN && SEG.ACK", []*models.Role{roleTCP}, []*models.MessageType{msgACK},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.55, 0.45, 0.5)
	b.addTransition(diag, "RcvACK", stSynRcvd, stEstablished, "SEG.ACK", []*models.Role{roleTCP}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.32)
	b.addTransition(diag, "RcvRST", stSynSent, stClosed, "SEG.RST || Timeout", []*models.Role{roleTCP}, []*models.MessageType{msgRST},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.35, 0.25, 1.25)

	// Active, Passive & Simultaneous Close
	b.addTransition(diag, "ListenClose", stSynRcvd, stFinWait1, "AppClose", []*models.Role{roleServer}, []*models.MessageType{msgFIN},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.35, 0.35, 1.50)
	b.addTransition(diag, "ActiveClose", stEstablished, stFinWait1, "AppClose", []*models.Role{roleClient}, []*models.MessageType{msgFIN},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.25, 0.72, 1.40)
	b.addTransition(diag, "PassiveFIN", stEstablished, stCloseWait, "SEG.FIN", []*models.Role{roleTCP}, []*models.MessageType{msgACK},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.78, 0.35, 1.40)
	b.addTransition(diag, "RcvFIN_ACK_1", stFinWait1, stFinWait2, "SEG.ACK", []*models.Role{roleTCP}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.45, 0.45, 1.48)
	b.addTransition(diag, "SimulFIN", stFinWait1, stClosing, "SEG.FIN && !SEG.ACK", []*models.Role{roleTCP}, []*models.MessageType{msgACK},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.33)
	b.addTransition(diag, "FastFIN_ACK", stFinWait1, stTimeWait, "SEG.FIN && SEG.ACK", []*models.Role{roleTCP}, []*models.MessageType{msgACK},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.82, 0.30, 0.5)
	b.addTransition(diag, "RcvPeerFIN", stFinWait2, stTimeWait, "SEG.FIN", []*models.Role{roleTCP}, []*models.MessageType{msgACK},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.55, 0.60, 1.33)
	b.addTransition(diag, "SimulDone", stClosing, stTimeWait, "SEG.ACK", []*models.Role{roleTCP}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.48)
	b.addTransition(diag, "PassiveClose", stCloseWait, stLastAck, "AppClose", []*models.Role{roleServer}, []*models.MessageType{msgFIN},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.48)

	// Clean outer return corridors back to CLOSED (Left lane X=40, Right lane X=1295)
	b.addTransition(diag, "2MSL_Expired", stTimeWait, stClosed, "Timer == 2*MSL", []*models.Role{roleTCP}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.25, 1.45)
	b.addTransition(diag, "FinalACK", stLastAck, stClosed, "SEG.ACK", []*models.Role{roleTCP}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.78, 1.25)

	b.addNote(diag, stEstablished,
		"RFC 9293 Three-Way & Simultaneous Handshake:\nSupports standard Client SYN -> SYN-ACK -> ACK, passive Server LISTEN -> SYN_RCVD -> ESTABLISHED, and symmetric SYN_SENT -> SYN_RCVD simultaneous open.",
		1345, 425, 430, 125)
	b.addNote(diag, stTimeWait,
		"TIME_WAIT 2*MSL Quiet Period:\nRetains the 4-tuple for twice Maximum Segment Lifetime so delayed duplicate segments on the network cannot corrupt a subsequent incarnation.",
		1345, 805, 430, 120)

	b.addSimObject("TCP Socket 10.0.4.12:443", stEstablished)
	return stack
}

// -----------------------------------------------------------------------------
// 4. Complex 2: ICAO/EUROCONTROL CPDLC Clearance & Sector Handover
// -----------------------------------------------------------------------------
func buildATCCPDLCClearance(t *testing.T) *level1stack.Level1Stack {
	t.Helper()
	stack, b := newSMBuilder(t, "gen_atc_cpdlc_clearance", "ICAO / EUROCONTROL ATN B1 CPDLC Clearance & Handover")

	roleCDA := b.addRole("ATCO Current Data Authority", "CDA")
	roleACFT := b.addRole("Aircraft FMS / CMU", "ACFT")
	roleNDA := b.addRole("ATCO Next Data Authority", "NDA")

	msgLogon := b.addMessage("CM_Logon_Connect", "ATN Context Management Logon & Current Data Authority session establishment.")
	msgDM20 := b.addMessage("DM20_REQUEST_LEVEL", "Downlink DM20: REQUEST CLIMB/DESCENT TO [flight level].")
	msgUM20 := b.addMessage("UM20_CLIMB_TO", "Uplink UM20: CLIMB TO AND MAINTAIN [flight level] (LACK required).")
	msgDM2 := b.addMessage("DM2_STANDBY", "Downlink DM2: STANDBY — flight crew assessing performance envelope.")
	msgDM0 := b.addMessage("DM0_WILCO", "Downlink DM0: WILCO — clearance accepted and executed in FMS.")
	msgDM1 := b.addMessage("DM1_UNABLE", "Downlink DM1: UNABLE — clearance declined due to weight or weather.")
	msgUM159 := b.addMessage("UM159_ERROR_VOICE", "CPDLC LACK/TRN timeout alert commanding immediate VHF voice reversion.")
	msgUM160 := b.addMessage("UM160_NEXT_DATA_AUTH", "Uplink UM160: NEXT DATA AUTHORITY [ICAO center] designated prior to boundary.")
	msgUM117 := b.addMessage("UM117_CONTACT_FREQ", "Uplink UM117 + End-Of-Service transferring active authority to NDA.")

	sm, diag := b.addStateMachine(
		"ICAO ATN B1 CPDLC Dialogue & Sector Handover",
		"EUROCONTROL Link 2000+ CPDLC Clearance & NDA Handover",
		true, true, true,
	)

	stInit, _ := b.addStartState(sm, diag, "FIR Entry", 525, 25, 110)

	stConnected, _ := b.addStyledState(
		sm, diag, nil,
		"Logon / Connected",
		"EstablishCDA_ATNSession", models.CriticalityDefault,
		[]string{"MonitorVDLMode2Link"}, models.CriticalityDefault,
		450, 95, 280, 100,
		"#E3F2FD", "#1565C0",
	)
	stReq, _ := b.addStyledState(
		sm, diag, nil,
		"Clearance Requested",
		"", models.CriticalityDefault,
		[]string{"HighlightDownlinkReqOnCWP"}, models.CriticalityDefault,
		85, 290, 275, 100,
		"#E8EAF6", "#3949AB",
	)
	stUplinkOpen, _ := b.addStyledState(
		sm, diag, nil,
		"Uplink Open",
		"StartLACK30s_TRN100s", models.CriticalityDefault,
		[]string{"BlockHandoverUntilClosed"}, models.CriticalityDefault,
		450, 285, 280, 112,
		"#FFF8E1", "#F57F17",
	)
	stUnable, _ := b.addStyledState(
		sm, diag, nil,
		"Unable",
		"RetainPreviousClearedFL", models.CriticalityDefault,
		[]string{"PromptATCOAlternative"}, models.CriticalityDefault,
		825, 290, 270, 100,
		"#FFF3E0", "#EF6C00",
	)
	stStandby, _ := b.addStyledState(
		sm, diag, nil,
		"Standby",
		"ExtendTRNTimer200s", models.CriticalityDefault,
		[]string{"CrewCheckingFMSOptimumFL"}, models.CriticalityDefault,
		85, 495, 275, 105,
		"#F3E5F5", "#6A1B9A",
	)
	stWilco, _ := b.addStyledState(
		sm, diag, nil,
		"Executed / Wilco",
		"CommitClearedLevelToFDPS", models.CriticalityDefault,
		[]string{"VerifyModeSSelectedAltDAP"}, models.CriticalityDefault,
		450, 495, 280, 110,
		"#E8F5E9", "#2E7D32",
	)
	stVoiceRevert, _ := b.addStyledState(
		sm, diag, nil,
		"Logical Ack Timeout / Voice Revert",
		"TriggerCWP_CPDLCFailAlert", models.CriticalityCritical,
		[]string{"RevertToSectorVHFVoice"}, models.CriticalityCritical,
		825, 495, 285, 115,
		"#FFEBEE", "#C62828",
	)
	stHandover, _ := b.addStyledState(
		sm, diag, nil,
		"NDA Handover",
		"ArmNextDataAuthority", models.CriticalityDefault,
		[]string{"AwaitSectorBoundaryTransfer"}, models.CriticalityDefault,
		450, 700, 280, 105,
		"#E0F2F1", "#00695C",
	)
	stEnd, _ := b.addEndState(sm, diag, "NDA Authority Active", 495, 875, 200)

	b.addTransition(diag, "ATN_Logon", stInit, stConnected, "ICAO24_FPLMatch", []*models.Role{roleACFT}, []*models.MessageType{msgLogon},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.66, 1.8)
	b.addTransition(diag, "PilotReqFL", stConnected, stReq, "InCDA_Sector", []*models.Role{roleACFT}, []*models.MessageType{msgDM20},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 0.5)
	b.addTransition(diag, "ApproveReq", stReq, stUplinkOpen, "MTCD_ConflictFree", []*models.Role{roleCDA}, []*models.MessageType{msgUM20},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.55, 0.5, 1.16)
	b.addTransition(diag, "TacticalClearance", stConnected, stUplinkOpen, "MTCD_ConflictFree", []*models.Role{roleCDA}, []*models.MessageType{msgUM20},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.45)
	b.addTransition(diag, "DeferStandby", stUplinkOpen, stStandby, "LACK_Rcvd", []*models.Role{roleACFT}, []*models.MessageType{msgDM2},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.20, 0.45, 0.5)
	b.addTransition(diag, "StandbyWilco", stStandby, stWilco, "FMS_ExecConfirmed", []*models.Role{roleACFT}, []*models.MessageType{msgDM0},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.55, 0.5, 1.16)
	b.addTransition(diag, "StandbyUnable", stStandby, stUnable, "BuffetMarginLow", []*models.Role{roleACFT}, []*models.MessageType{msgDM1},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.25, 1.45)
	b.addTransition(diag, "DirectWilco", stUplinkOpen, stWilco, "LACK_Rcvd && EnvelopeOK", []*models.Role{roleACFT}, []*models.MessageType{msgDM0},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.45)
	b.addTransition(diag, "DirectUnable", stUplinkOpen, stUnable, "WeatherOrWeightLimit", []*models.Role{roleACFT}, []*models.MessageType{msgDM1},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.45, 0.5, 1.17)
	b.addTransition(diag, "CloseUnable", stUnable, stConnected, "DialogueClosed", []*models.Role{roleCDA}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.55, 0.45, 0.5)
	b.addTransition(diag, "LACK_Timeout", stUplinkOpen, stVoiceRevert, "t_LACK > 30s || t_TRN > 100s", []*models.Role{roleCDA}, []*models.MessageType{msgUM159},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.82, 0.32, 1.42)
	b.addTransition(diag, "VoiceResolved", stVoiceRevert, stConnected, "VHF_ReadbackVerified", []*models.Role{roleCDA}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.25, 1.18)
	b.addTransition(diag, "DialogueComplete", stWilco, stConnected, "!NearSectorBoundary", []*models.Role{roleCDA}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.30, 0.80, -1.42)
	b.addTransition(diag, "DesignateNDA", stWilco, stHandover, "OLDI_ACT_Sent && OpenUplinks == 0", []*models.Role{roleCDA}, []*models.MessageType{msgUM160},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.45)
	b.addTransition(diag, "TransferToNDA", stHandover, stEnd, "BoundaryCrossed", []*models.Role{roleNDA}, []*models.MessageType{msgUM117},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.90, 1.35)

	b.addNote(diag, stUplinkOpen,
		"ED-110B / Doc 10037 Handover Interlock:\nWhile any uplink clearance is in Uplink Open or Standby, automatic NDA transfer is inhibited until closed by DM0 WILCO, DM1 UNABLE, or Voice Revert.",
		1175, 275, 430, 125)
	b.addNote(diag, stVoiceRevert,
		"LACK & Operational Response Timers:\nMissing ATN Logical Ack (>30s) or missing pilot operational reply (>100s) voids the data-link clearance and mandates VHF voice readback.",
		1175, 490, 430, 120)

	b.addSimObject("AFR418 (A350-900 FL370)", stConnected)
	return stack
}

// -----------------------------------------------------------------------------
// 5. Complex 3: Commercial Aircraft AFCS Autopilot Mode Logic
// -----------------------------------------------------------------------------
func buildFlightAutopilotModes(t *testing.T) *level1stack.Level1Stack {
	t.Helper()
	stack, b := newSMBuilder(t, "gen_flight_autopilot_modes", "Commercial Aircraft AFCS Autopilot Mode Logic")

	rolePilot := b.addRole("FlightCrew_MCP", "PILOT")
	roleFCC := b.addRole("FlightControlComputer", "FCC")
	roleMon := b.addRole("ComparatorMonitor", "MON")

	msgFD := b.addMessage("FMA_1FD2", "Flight Mode Annunciator: Dual Flight Director command bars active.")
	msgBasic := b.addMessage("FMA_HDG_PITCH", "FMA tactical hold modes: HDG HOLD / PITCH HOLD.")
	msgVNAV := b.addMessage("FMA_LNAV_VNAV", "FMA FMS-coupled 4D trajectory guidance: LNAV / VNAV PATH.")
	msgLOC := b.addMessage("FMA_LOC_STAR", "FMA lateral ILS localizer beam capture: LOC* -> LOC.")
	msgGS := b.addMessage("FMA_LOC_GS", "FMA coupled precision approach: LOC / G/S.")
	msgLand3 := b.addMessage("FMA_LAND3_FLARE", "FMA triple-redundant Cat IIIB autoland: LAND 3 / FLARE / ROLLOUT.")
	msgTOGA := b.addMessage("FMA_TOGA_SRS", "FMA go-around mode: THRUST TOGA / SRS / GA TRK.")
	msgWarn := b.addMessage("EICAS_AP_DISAGREE", "Master Caution & aural cavalry-charge warning on cross-channel FCC disagree.")

	sm, diag := b.addStateMachine(
		"AFCS Lateral & Vertical Mode State Machine",
		"Commercial Aircraft AFCS Autopilot, Cat III Autoland & TOGA Modes",
		true, true, true,
	)

	// Clean 3-column x 4-row Avionics Mode Matrix (Col X = 95, 515, 935; Width = 285)
	stInit, _ := b.addStartState(sm, diag, "DC/AC Avionics On", 155, 25, 160)

	stDisengaged, _ := b.addStyledState(
		sm, diag, nil,
		"Disengaged",
		"OpenServoClutches", models.CriticalityDefault,
		[]string{"ManualNormalLawFBW"}, models.CriticalityDefault,
		95, 95, 285, 102,
		"#ECEFF1", "#455A64",
	)
	stFDArmed, _ := b.addStyledState(
		sm, diag, nil,
		"Flight Director Armed",
		"DrivePFDCommandBars", models.CriticalityDefault,
		[]string{"ComputeFDGuidanceCues"}, models.CriticalityDefault,
		515, 95, 285, 102,
		"#E3F2FD", "#1565C0",
	)
	stDisagree, _ := b.addStyledState(
		sm, diag, nil,
		"Dual-Channel Disagree Degradation",
		"LatchEICAS_MasterCaution", models.CriticalityCritical,
		[]string{"IsolateFaultedFCCChannel"}, models.CriticalityCritical,
		935, 90, 295, 115,
		"#FFEBEE", "#C62828",
	)

	stBasic, _ := b.addStyledState(
		sm, diag, nil,
		"Basic Roll/Pitch Hold",
		"SyncCurrentPitchAndBank", models.CriticalityDefault,
		[]string{"DriveAileronElevatorServos"}, models.CriticalityDefault,
		95, 300, 285, 108,
		"#E8EAF6", "#3949AB",
	)
	stLNAVVNAV, _ := b.addStyledState(
		sm, diag, nil,
		"LNAV/VNAV Coupled",
		"CoupleFMSActiveRoute", models.CriticalityDefault,
		[]string{"Track4DLateralVerticalPath"}, models.CriticalityDefault,
		515, 300, 285, 108,
		"#E8F5E9", "#2E7D32",
	)
	stTOGA, _ := b.addStyledState(
		sm, diag, nil,
		"Go-Around (TOGA)",
		"AdvanceAutothrustTOGA", models.CriticalityCritical,
		[]string{"FlySpeedReferenceSystemSRS"}, models.CriticalityCritical,
		935, 300, 295, 108,
		"#FFF3E0", "#EF6C00",
	)

	stLOCCap, _ := b.addStyledState(
		sm, diag, nil,
		"ILS Localizer Capture",
		"CaptureLOCBeam", models.CriticalityDefault,
		[]string{"NullLocalizerDDM"}, models.CriticalityDefault,
		95, 510, 285, 108,
		"#E0F7FA", "#00838F",
	)
	stGSCoupled, _ := b.addStyledState(
		sm, diag, nil,
		"Glide-Slope Coupled",
		"EngageMultiChannelVoting", models.CriticalityDefault,
		[]string{"TrackLOCAndGlideSlope"}, models.CriticalityDefault,
		515, 510, 285, 108,
		"#E0F2F1", "#00695C",
	)
	stAutoland, _ := b.addStyledState(
		sm, diag, nil,
		"Cat III Autoland Flare/Rollout",
		"Execute50ftFlareAndRetard", models.CriticalityCritical,
		[]string{"TrackRunwayLOCRollout"}, models.CriticalityCritical,
		935, 510, 295, 115,
		"#F3E5F5", "#6A1B9A",
	)

	stTaxiEnd, _ := b.addEndState(sm, diag, "Rollout Complete / Taxi", 980, 710, 215)

	b.addTransition(diag, "PowerUpBITE", stInit, stDisengaged, "ADIRU_Aligned", []*models.Role{roleFCC}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 1.0, 0.77, 1.75)
	b.addTransition(diag, "FD_SwitchON", stDisengaged, stFDArmed, "AttitudeValid", []*models.Role{rolePilot}, []*models.MessageType{msgFD},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.45, 0.45, 1.24)
	b.addTransition(diag, "FD_SwitchOFF", stFDArmed, stDisengaged, "BothFDOff", []*models.Role{rolePilot}, nil,
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.75, 0.75, -0.24)
	b.addTransition(diag, "EngageAP", stFDArmed, stBasic, "RA > 100ft && StickForce < 15N", []*models.Role{rolePilot}, []*models.MessageType{msgBasic},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.25, 0.78, 1.48)
	b.addTransition(diag, "InstinctiveDisc", stBasic, stDisengaged, "SidestickTakeoverBtn", []*models.Role{rolePilot}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.35, 0.35, -0.45)
	b.addTransition(diag, "CoupleFMS", stBasic, stLNAVVNAV, "FMS_LegActive", []*models.Role{rolePilot}, []*models.MessageType{msgVNAV},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.45, 0.45, 1.24)
	b.addTransition(diag, "TacticalPull", stLNAVVNAV, stBasic, "MCP_HDG_Pulled", []*models.Role{rolePilot}, []*models.MessageType{msgBasic},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.75, 0.75, -0.24)
	b.addTransition(diag, "InterceptLOC_Tactical", stBasic, stLOCCap, "APPR_Armed && |LOC| < 2.0dot", []*models.Role{roleFCC}, []*models.MessageType{msgLOC},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.5, 1.48)
	b.addTransition(diag, "InterceptLOC_FMS", stLNAVVNAV, stLOCCap, "APPR_Armed && |LOC| < 2.0dot", []*models.Role{roleFCC}, []*models.MessageType{msgLOC},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.25, 0.80, 1.45)
	b.addTransition(diag, "CaptureGS", stLOCCap, stGSCoupled, "|GS| < 0.5dot && FromBelow", []*models.Role{roleFCC}, []*models.MessageType{msgGS},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.24)
	b.addTransition(diag, "EngageLAND3", stGSCoupled, stAutoland, "RA < 50ft && DualRA_Valid", []*models.Role{roleFCC}, []*models.MessageType{msgLand3},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, 1.24)
	b.addTransition(diag, "ApproachTOGA", stGSCoupled, stTOGA, "TOGA_Detent", []*models.Role{rolePilot}, []*models.MessageType{msgTOGA},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.75, 0.30, -0.45)
	b.addTransition(diag, "BalkedTOGA", stAutoland, stTOGA, "TOGA_Detent && RA > 15ft", []*models.Role{rolePilot}, []*models.MessageType{msgTOGA},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.65, 0.65, -0.45)
	b.addTransition(diag, "ReEngageFMS", stTOGA, stLNAVVNAV, "RA > AccelAlt && FlapsUp", []*models.Role{rolePilot}, []*models.MessageType{msgVNAV},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.5, -0.24)
	b.addTransition(diag, "ServoMiscompare", stGSCoupled, stDisagree, "|FCC_A - FCC_B| > 1.5deg", []*models.Role{roleMon}, []*models.MessageType{msgWarn},
		models.ORIENTATION_VERTICAL, models.ORIENTATION_HORIZONTAL, 0.5, 0.75, 0.5)
	b.addTransition(diag, "DowngradeToFD", stDisagree, stFDArmed, "ServosTripped", []*models.Role{roleMon}, []*models.MessageType{msgFD},
		models.ORIENTATION_HORIZONTAL, models.ORIENTATION_HORIZONTAL, 0.45, 0.45, -0.24)
	b.addTransition(diag, "VacateRunway", stAutoland, stTaxiEnd, "GS < 40kt && AP_Disconnect", []*models.Role{rolePilot}, nil,
		models.ORIENTATION_VERTICAL, models.ORIENTATION_VERTICAL, 0.5, 0.90, 1.40)

	b.addNote(diag, stAutoland,
		"CS-AWO Cat IIIB Fail-Operational Autoland:\nDual/triple FCC channel voting engages LAND 3 at 1500 ft RA, executes exponential pitch flare at 50 ft RA, auto-retards thrust, and tracks localizer centerline during rollout.",
		1300, 495, 440, 130)
	b.addNote(diag, stDisagree,
		"Cross-Channel Comparator Trip:\nIf FCC command discrepancy exceeds 1.5 deg or an ILS receiver fails below 1000 ft RA, the monitor trips servos, sounds Master Caution, and reverts to Flight Director bars.",
		1300, 85, 440, 125)

	b.addSimObject("F-GZNP (AFCS Dual-FCC)", stLNAVVNAV)
	return stack
}

// TestGenerateExamples regenerates the 5 curated reference examples when GENERATE_EXAMPLES=1.
func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("skipping example generation; set GENERATE_EXAMPLES=1 to regenerate data/*.go examples")
	}

	finalizeAndSaveSM(t, buildSimpleTrafficLights(t), "simple_traffic_lights.go")
	finalizeAndSaveSM(t, buildSimpleBadgeDoorLock(t), "simple_badge_door_lock.go")
	finalizeAndSaveSM(t, buildTCPConnectionRFC9293(t), "tcp_connection_rfc9293.go")
	finalizeAndSaveSM(t, buildATCCPDLCClearance(t), "atc_cpdlc_clearance.go")
	finalizeAndSaveSM(t, buildFlightAutopilotModes(t), "flight_autopilot_modes.go")
}

// TestExamplesLoadAndMenu verifies data/ cleanliness, stage loading, active SVG diagrams,
// non-overlapping state geometry, and the UI Examples tree menu (excluding stage.go).
func TestExamplesLoadAndMenu(t *testing.T) {
	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatalf("failed reading data directory: %v", err)
	}

	var goFiles []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "issue") {
			t.Errorf("unexpected issue file in data/: %s", name)
		}
		if name != "stage.go" {
			goFiles = append(goFiles, name)
		}
	}
	slices.Sort(goFiles)
	if !slices.Equal(goFiles, expectedStatemachineExamples) {
		t.Fatalf("data/ example files = %v, want %v", goFiles, expectedStatemachineExamples)
	}

	// Verify each of the 5 examples loads cleanly via level1stack + models.NewStager
	for _, name := range expectedStatemachineExamples {
		t.Run(name, func(t *testing.T) {
			stack := level1stack.NewLevel1StackDelta("test_"+name, "data/"+name, "", true, false, false, true)
			stager := models.NewStager(stack.R, stack.Stage, stack.Probe, "")
			stage := stack.Stage

			diagrams := stage.GetInstancesSorted[*models.Diagram]()
			if len(diagrams) == 0 {
				t.Fatalf("%s: expected at least 1 Diagram", name)
			}

			checkedCount := 0
			var activeDiag *models.Diagram
			for _, d := range diagrams {
				if d.IsChecked {
					checkedCount++
					activeDiag = d
				}
			}
			if checkedCount != 1 || activeDiag == nil {
				t.Fatalf("%s: expected exactly 1 checked Diagram, got %d", name, checkedCount)
			}

			svgObj := stager.GetSvgObject()
			if svgObj == nil || len(svgObj.Layers) == 0 {
				t.Fatalf("%s: expected rendered SVG object on checked diagram", name)
			}
			layer := svgObj.Layers[0]
			if len(layer.Rects) < 5 || len(layer.Links) < 5 {
				t.Fatalf("%s: unexpectedly sparse SVG: rects=%d links=%d", name, len(layer.Rects), len(layer.Links))
			}

			// Verify non-overlapping state shapes among non-composite siblings on every diagram
			for _, d := range diagrams {
				for i := 0; i < len(d.State_Shapes); i++ {
					a := d.State_Shapes[i]
					if a.State == nil || a.IsHidden {
						continue
					}
					for j := i + 1; j < len(d.State_Shapes); j++ {
						bShape := d.State_Shapes[j]
						if bShape.State == nil || bShape.IsHidden {
							continue
						}
						if isStateAncestor(a.State, bShape.State) || isStateAncestor(bShape.State, a.State) {
							continue
						}
						if rectsOverlap(a.X, a.Y, a.Width, a.Height, bShape.X, bShape.Y, bShape.Width, bShape.Height) {
							t.Errorf("%s (%s): overlapping state shapes %q and %q", name, d.Name, a.Name, bShape.Name)
						}
					}
				}
			}
		})
	}

	// Verify Examples menu in UX tree uses embedded dataFS, lists all 5 examples, and excludes stage.go
	models.DataFS = &dataFS
	menuStack := level1stack.NewLevel1StackDelta("test_examples_menu", "data/stage.go", "", true, false, false, true)
	menuStager := models.NewStager(menuStack.R, menuStack.Stage, menuStack.Probe, "")

	var examplesNode *tree.Node
	for _, tr := range menuStager.GetTreeStage().GetInstancesSorted[*tree.Tree]() {
		for _, rn := range tr.RootNodes {
			if rn.Name == "Examples" {
				examplesNode = rn
				break
			}
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatalf("expected Examples root node with Menu in treeStage")
	}

	var buttonNames []string
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Errorf("stage.go must not appear in Examples Menu")
		}
		buttonNames = append(buttonNames, btn.Name)
	}
	slices.Sort(buttonNames)
	if !slices.Equal(buttonNames, expectedStatemachineExamples) {
		t.Fatalf("Examples Menu buttons = %v, want %v", buttonNames, expectedStatemachineExamples)
	}

	// Click an example button to confirm live switching via embedded DataFS works cleanly
	examplesNode.Menu.Buttons[0].OnClick()
	if len(menuStack.Stage.GetInstancesSorted[*models.StateMachine]()) == 0 {
		t.Fatalf("clicking Examples Menu button %q produced an empty stage", examplesNode.Menu.Buttons[0].Name)
	}
}

func isStateAncestor(anc, desc *models.State) bool {
	for cur := desc.Parent; cur != nil; cur = cur.Parent {
		if cur == anc {
			return true
		}
	}
	return slices.Contains(anc.SubStates, desc)
}

func rectsOverlap(ax, ay, aw, ah, bx, by, bw, bh float64) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}

package models

import (
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
)

// PopulateSampleMultiDSMStage populates a realistic Drone Flight Control requirement specification
// alongside ArchitecturalAllocation and VerificationCase links in the composing trace stage.
func PopulateSampleMultiDSMStage(traceStage *Stage) {
	rStage := traceStage.ReqStage

	rootLib := (&req.Library{
		Name:                        "Flight Control ReqIF Bundle",
		Description:                 "OMG ReqIF 1.2 System Requirements for Autonomous Drone Flight Control",
		Identifier:                  "_reqif_header_drone_fcs",
		Title:                       "Autonomous Drone Flight Control System Requirements",
		Comment:                     "Sample Multi-DSM ReqIF bundle with architectural allocations and V&V links",
		CreationTime:                "2026-11-30T00:00:00Z",
		RepositoryID:                "repo-drone-fcs-001",
		ReqIFToolID:                 "Gong ReqIF DSM",
		ReqIFVersion:                "1.0",
		SourceToolID:                "Gong ReqIF DSM",
		IsRootLibrary:               true,
		IsDiagramsNodeExpanded:      true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:   true,
		IsSpecRelationsNodeExpanded: true,
	}).Stage(rStage)
	rootLib.SetIsExpanded(true)

	// 1. Datatypes
	dtString := (&req.DatatypeDefinition{
		Name:       "T_String",
		Identifier: "_dt_string",
		Kind:       req.DATATYPE_STRING,
		MaxLength:  1024,
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	dtXHTML := (&req.DatatypeDefinition{
		Name:       "T_XHTML",
		Identifier: "_dt_xhtml",
		Kind:       req.DATATYPE_XHTML,
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	evCritical := (&req.EnumValue{
		Name:         "Critical",
		Identifier:   "_ev_prio_critical",
		Key:          1,
		OtherContent: "Crimson",
		LastChange:   rootLib.CreationTime,
	}).Stage(rStage)
	evHigh := (&req.EnumValue{
		Name:         "High",
		Identifier:   "_ev_prio_high",
		Key:          2,
		OtherContent: "Navy",
		LastChange:   rootLib.CreationTime,
	}).Stage(rStage)
	evMedium := (&req.EnumValue{
		Name:         "Medium",
		Identifier:   "_ev_prio_medium",
		Key:          3,
		OtherContent: "Sea_Green",
		LastChange:   rootLib.CreationTime,
	}).Stage(rStage)

	dtPriority := (&req.DatatypeDefinition{
		Name:            "T_Priority",
		Identifier:      "_dt_priority",
		Kind:            req.DATATYPE_ENUMERATION,
		SpecifiedValues: []*req.EnumValue{evCritical, evHigh, evMedium},
		LastChange:      rootLib.CreationTime,
	}).Stage(rStage)

	rootLib.DatatypeDefinitions = []*req.DatatypeDefinition{dtString, dtXHTML, dtPriority}

	// 2. Attribute Definitions & SpecTypes
	adPUID := (&req.AttributeDefinition{
		Name:        "IE PUID",
		Identifier:  "_ad_puid",
		Datatype:    dtString,
		IsEditable:  true,
		ShowInTitle: true,
		Rank:        1,
		LastChange:  rootLib.CreationTime,
	}).Stage(rStage)

	adChapter := (&req.AttributeDefinition{
		Name:        "ReqIF.ChapterName",
		Identifier:  "_ad_chapter_name",
		Datatype:    dtXHTML,
		IsEditable:  true,
		ShowInTitle: true,
		Rank:        1,
		LastChange:  rootLib.CreationTime,
	}).Stage(rStage)

	adText := (&req.AttributeDefinition{
		Name:          "ReqIF.Text",
		Identifier:    "_ad_req_text",
		Datatype:      dtXHTML,
		IsEditable:    true,
		ShowInSubject: true,
		Rank:          2,
		LastChange:    rootLib.CreationTime,
	}).Stage(rStage)

	adPriority := (&req.AttributeDefinition{
		Name:        "Priority",
		Identifier:  "_ad_priority",
		Datatype:    dtPriority,
		IsEditable:  true,
		ShowInTable: true,
		Rank:        3,
		LastChange:  rootLib.CreationTime,
	}).Stage(rStage)

	sotHeading := (&req.SpecObjectType{
		Name:           "Heading Type",
		Identifier:     "_sot_heading",
		SpecAttributes: []*req.AttributeDefinition{adChapter, adText},
		IsNodeExpanded: true,
		IsHeading:      true,
		LastChange:     rootLib.CreationTime,
	}).Stage(rStage)

	sotRequirement := (&req.SpecObjectType{
		Name:           "System Requirement",
		Identifier:     "_sot_sys_req",
		SpecAttributes: []*req.AttributeDefinition{adPUID, adText, adPriority},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     rootLib.CreationTime,
	}).Stage(rStage)

	sptDoc := (&req.SpecificationType{
		Name:       "System Requirements Specification",
		Identifier: "_spt_srs",
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	srtDerives := (&req.SpecRelationType{
		Name:       "DerivesFrom",
		Identifier: "_srt_derives_from",
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	srtRefines := (&req.SpecRelationType{
		Name:       "Refines",
		Identifier: "_srt_refines",
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	rootLib.SpecObjectTypes = []*req.SpecObjectType{sotHeading, sotRequirement}
	rootLib.SpecificationTypes = []*req.SpecificationType{sptDoc}
	rootLib.SpecRelationTypes = []*req.SpecRelationType{srtDerives, srtRefines}

	// 3. SpecObjects
	soSec1 := (&req.SpecObject{
		Name:        "SEC-1",
		Identifier:  "_so_sec_1",
		Type:        sotHeading,
		ChapterName: "Flight Control & Safety Requirements",
		Text:        "Top-level flight stability, attitude estimation, and geofence safety requirements.",
		LastChange:  rootLib.CreationTime,
	}).Stage(rStage)

	avPrio1 := (&req.AttributeValue{
		Name:       "SYS-REQ-001.Priority",
		Definition: adPriority,
		EnumValues: []*req.EnumValue{evCritical},
	}).Stage(rStage)
	soReq1 := (&req.SpecObject{
		Name:       "SYS-REQ-001",
		Identifier: "_so_sys_req_001",
		Type:       sotRequirement,
		PUID:       "SYS-REQ-001",
		Text:       "The flight controller shall maintain roll and pitch attitude within +/- 1.5 deg under 12 m/s wind gusts.",
		Values:     []*req.AttributeValue{avPrio1},
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	avPrio2 := (&req.AttributeValue{
		Name:       "SYS-REQ-002.Priority",
		Definition: adPriority,
		EnumValues: []*req.EnumValue{evHigh},
	}).Stage(rStage)
	soReq2 := (&req.SpecObject{
		Name:       "SYS-REQ-002",
		Identifier: "_so_sys_req_002",
		Type:       sotRequirement,
		PUID:       "SYS-REQ-002",
		Text:       "The state estimator shall fuse 6-DoF IMU measurements at an update rate of at least 400 Hz.",
		Values:     []*req.AttributeValue{avPrio2},
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	avPrio3 := (&req.AttributeValue{
		Name:       "SYS-REQ-003.Priority",
		Definition: adPriority,
		EnumValues: []*req.EnumValue{evCritical},
	}).Stage(rStage)
	soReq3 := (&req.SpecObject{
		Name:       "SYS-REQ-003",
		Identifier: "_so_sys_req_003",
		Type:       sotRequirement,
		PUID:       "SYS-REQ-003",
		Text:       "The geofence monitor shall command autonomous Return-To-Home within 250 ms of corridor exit.",
		Values:     []*req.AttributeValue{avPrio3},
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	rootLib.SpecObjects = []*req.SpecObject{soSec1, soReq1, soReq2, soReq3}

	// 4. SpecRelations
	rel1 := (&req.SpecRelation{
		Name:       "REL-DERIVE-001",
		Identifier: "_sr_derive_001",
		Type:       srtDerives,
		Source:     soReq2,
		Target:     soReq1,
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	rel2 := (&req.SpecRelation{
		Name:       "REL-REFINE-002",
		Identifier: "_sr_refine_002",
		Type:       srtRefines,
		Source:     soReq1,
		Target:     soSec1,
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)

	rootLib.SpecRelations = []*req.SpecRelation{rel1, rel2}

	// 5. Specification & SpecHierarchy tree
	shReq2 := (&req.SpecHierarchy{
		Name:       "SYS-REQ-002",
		Identifier: "_sh_req_002",
		IsEditable: true,
		Object:     soReq2,
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)
	shReq1 := (&req.SpecHierarchy{
		Name:                   "SYS-REQ-001",
		Identifier:             "_sh_req_001",
		IsEditable:             true,
		Object:                 soReq1,
		Children:               []*req.SpecHierarchy{shReq2},
		IsChildrenNodeExpanded: true,
		LastChange:             rootLib.CreationTime,
	}).Stage(rStage)
	shReq3 := (&req.SpecHierarchy{
		Name:       "SYS-REQ-003",
		Identifier: "_sh_req_003",
		IsEditable: true,
		Object:     soReq3,
		LastChange: rootLib.CreationTime,
	}).Stage(rStage)
	shSec1 := (&req.SpecHierarchy{
		Name:                   "SEC-1",
		Identifier:             "_sh_sec_1",
		IsEditable:             true,
		Object:                 soSec1,
		Children:               []*req.SpecHierarchy{shReq1, shReq3},
		IsChildrenNodeExpanded: true,
		LastChange:             rootLib.CreationTime,
	}).Stage(rStage)

	spec := (&req.Specification{
		Name:                   "SRS-FCS-001",
		Identifier:             "_spec_srs_fcs_001",
		Type:                   sptDoc,
		Children:               []*req.SpecHierarchy{shSec1},
		IsChildrenNodeExpanded: true,
		IsNodeExpanded:         true,
		IsSelected:             true,
		IsWithHeadingNumbering: true,
		LastChange:             rootLib.CreationTime,
	}).Stage(rStage)
	rootLib.Specifications = []*req.Specification{spec}

	// 6. Visual ReqIF Traceability Diagram (stage-local, not // gong:export)
	diag := (&req.DiagramReq{
		Name:             "Flight Control Traceability",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1200,
		Height:           760,
		DefaultBoxWidth:  310,
		DefaultBoxHeigth: 120,
		SpecObjects:      []*req.SpecObject{soSec1, soReq1, soReq2, soReq3},
		SpecRelations:    []*req.SpecRelation{rel1, rel2},
	}).Stage(rStage)

	mkShape := func(obj *req.SpecObject, x, y float64) *req.SpecObjectShape {
		sh := (&req.SpecObjectShape{
			Name:       obj.Name + "-" + diag.Name,
			SpecObject: obj,
		}).Stage(rStage)
		sh.SetX(x)
		sh.SetY(y)
		sh.SetWidth(310)
		sh.SetHeight(120)
		return sh
	}
	diag.SpecObject_Shapes = []*req.SpecObjectShape{
		mkShape(soSec1, 410, 50),
		mkShape(soReq1, 210, 240),
		mkShape(soReq3, 620, 240),
		mkShape(soReq2, 210, 440),
	}

	mkRelShape := func(rel *req.SpecRelation) *req.SpecRelationShape {
		rsh := (&req.SpecRelationShape{
			Name:         rel.Name + "-" + diag.Name,
			SpecRelation: rel,
			Start:        rel.Source,
			End:          rel.Target,
		}).Stage(rStage)
		rsh.SetStartOrientation(req.ORIENTATION_VERTICAL)
		rsh.SetEndOrientation(req.ORIENTATION_VERTICAL)
		rsh.SetStartRatio(0.5)
		rsh.SetEndRatio(0.5)
		rsh.SetCornerOffsetRatio(1.4)
		return rsh
	}
	diag.SpecRelation_Shapes = []*req.SpecRelationShape{
		mkRelShape(rel1),
		mkRelShape(rel2),
	}
	rootLib.Diagrams = []*req.DiagramReq{diag}

	// 7. Composing Multi-DSM Trace stage (allocations & V&V test cases)
	_ = (&ArchitecturalAllocation{
		Name:        "Alloc_AttitudeControlLoop",
		Subsystem:   "FCS_InnerLoopController",
		Rationale:   "Inner-loop PID/LQR controller enforces roll/pitch bounds.",
		Requirement: soReq1,
	}).Stage(traceStage)

	_ = (&ArchitecturalAllocation{
		Name:        "Alloc_IMUFusionFilter",
		Subsystem:   "Navigation_EKF_400Hz",
		Rationale:   "Dedicated RTOS high-rate task fuses gyro/accel samples.",
		Requirement: soReq2,
	}).Stage(traceStage)

	_ = (&ArchitecturalAllocation{
		Name:        "Alloc_GeofenceSupervisor",
		Subsystem:   "Safety_Monitor_FPGA",
		Rationale:   "Hardware watchdog triggers RTH override within 250 ms.",
		Requirement: soReq3,
	}).Stage(traceStage)

	_ = (&VerificationCase{
		Name:                 "VC-HIL-001_WindGustBench",
		Method:               VERIFY_TEST,
		Procedure:            "Hardware-in-the-loop turbulent gust injection at 12 m/s.",
		VerifiedRequirements: []*req.SpecObject{soReq1, soReq2},
	}).Stage(traceStage)

	_ = (&VerificationCase{
		Name:                 "VC-SIM-002_GeofenceBreach",
		Method:               VERIFY_DEMONSTRATION,
		Procedure:            "Monte-Carlo boundary crossing latency test (< 250 ms).",
		VerifiedRequirements: []*req.SpecObject{soReq3},
	}).Stage(traceStage)

	traceStage.Commit()
}

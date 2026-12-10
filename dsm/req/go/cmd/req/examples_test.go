//go:build !js

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fullstack-lang/gong/dsm/req/go/models"
	tree "github.com/fullstack-lang/gong/lib/tree/go/models"
)

type reqStdSchema struct {
	dtStr   *models.DatatypeDefinition
	dtXHTML *models.DatatypeDefinition
	dtInt   *models.DatatypeDefinition
	dtReal  *models.DatatypeDefinition
	dtBool  *models.DatatypeDefinition

	adPUID    *models.AttributeDefinition
	adChapter *models.AttributeDefinition
	adText    *models.AttributeDefinition

	sotHeading *models.SpecObjectType
	sptSRS     *models.SpecificationType

	srtSatisfies *models.SpecRelationType
	srtDerives   *models.SpecRelationType
	srtRefines   *models.SpecRelationType
}

func initReqStdSchema(stage *models.Stage, lib *models.Library, creationTime string) *reqStdSchema {
	dtStr := (&models.DatatypeDefinition{
		Name:       "T_String",
		Identifier: "_dt_string",
		Kind:       models.DATATYPE_STRING,
		MaxLength:  1024,
		LastChange: creationTime,
	}).Stage(stage)
	dtXHTML := (&models.DatatypeDefinition{
		Name:       "T_XHTML",
		Identifier: "_dt_xhtml",
		Kind:       models.DATATYPE_XHTML,
		LastChange: creationTime,
	}).Stage(stage)
	dtInt := (&models.DatatypeDefinition{
		Name:       "T_Integer",
		Identifier: "_dt_int",
		Kind:       models.DATATYPE_INTEGER,
		Min:        0,
		Max:        1000000,
		LastChange: creationTime,
	}).Stage(stage)
	dtReal := (&models.DatatypeDefinition{
		Name:       "T_Real",
		Identifier: "_dt_real",
		Kind:       models.DATATYPE_REAL,
		Accuracy:   3,
		LastChange: creationTime,
	}).Stage(stage)
	dtBool := (&models.DatatypeDefinition{
		Name:       "T_Boolean",
		Identifier: "_dt_bool",
		Kind:       models.DATATYPE_BOOLEAN,
		LastChange: creationTime,
	}).Stage(stage)

	lib.DatatypeDefinitions = append(lib.DatatypeDefinitions, dtStr, dtXHTML, dtInt, dtReal, dtBool)

	adPUID := (&models.AttributeDefinition{
		Name:        "IE PUID",
		Identifier:  "_ad_puid",
		Datatype:    dtStr,
		IsEditable:  true,
		ShowInTitle: true,
		Rank:        1,
		LastChange:  creationTime,
	}).Stage(stage)
	adChapter := (&models.AttributeDefinition{
		Name:        "ReqIF.ChapterName",
		Identifier:  "_ad_chapter_name",
		Datatype:    dtXHTML,
		IsEditable:  true,
		ShowInTitle: true,
		Rank:        1,
		LastChange:  creationTime,
	}).Stage(stage)
	adText := (&models.AttributeDefinition{
		Name:          "ReqIF.Text",
		Identifier:    "_ad_req_text",
		Datatype:      dtXHTML,
		IsEditable:    true,
		ShowInSubject: true,
		Rank:          2,
		LastChange:    creationTime,
	}).Stage(stage)

	sotHeading := (&models.SpecObjectType{
		Name:           "Section Heading",
		Identifier:     "_sot_heading",
		SpecAttributes: []*models.AttributeDefinition{adChapter, adText},
		IsNodeExpanded: true,
		IsHeading:      true,
		ShowRelations:  false,
		LastChange:     creationTime,
	}).Stage(stage)
	lib.SpecObjectTypes = append(lib.SpecObjectTypes, sotHeading)

	sptSRS := (&models.SpecificationType{
		Name:       "System Requirements Specification",
		Identifier: "_spt_srs",
		LastChange: creationTime,
	}).Stage(stage)
	lib.SpecificationTypes = append(lib.SpecificationTypes, sptSRS)

	srtSatisfies := (&models.SpecRelationType{
		Name:       "Satisfies",
		Identifier: "_srt_satisfies",
		LastChange: creationTime,
	}).Stage(stage)
	srtDerives := (&models.SpecRelationType{
		Name:       "DerivesFrom",
		Identifier: "_srt_derives_from",
		LastChange: creationTime,
	}).Stage(stage)
	srtRefines := (&models.SpecRelationType{
		Name:       "Refines",
		Identifier: "_srt_refines",
		LastChange: creationTime,
	}).Stage(stage)
	lib.SpecRelationTypes = append(lib.SpecRelationTypes, srtSatisfies, srtDerives, srtRefines)

	return &reqStdSchema{
		dtStr:        dtStr,
		dtXHTML:      dtXHTML,
		dtInt:        dtInt,
		dtReal:       dtReal,
		dtBool:       dtBool,
		adPUID:       adPUID,
		adChapter:    adChapter,
		adText:       adText,
		sotHeading:   sotHeading,
		sptSRS:       sptSRS,
		srtSatisfies: srtSatisfies,
		srtDerives:   srtDerives,
		srtRefines:   srtRefines,
	}
}

func newReqEnumDatatype(stage *models.Stage, lib *models.Library, name, id, creationTime string, items []struct {
	name  string
	color string
}) (*models.DatatypeDefinition, map[string]*models.EnumValue) {
	evMap := make(map[string]*models.EnumValue, len(items))
	var evSlice []*models.EnumValue
	for i, it := range items {
		ev := (&models.EnumValue{
			Name:         it.name,
			Identifier:   id + "_ev_" + strings.ToLower(strings.NewReplacer(" ", "_", "-", "_", "/", "_").Replace(it.name)),
			Key:          i + 1,
			OtherContent: it.color,
			LastChange:   creationTime,
		}).Stage(stage)
		evMap[it.name] = ev
		evSlice = append(evSlice, ev)
	}
	dt := (&models.DatatypeDefinition{
		Name:            name,
		Identifier:      id,
		Kind:            models.DATATYPE_ENUMERATION,
		SpecifiedValues: evSlice,
		LastChange:      creationTime,
	}).Stage(stage)
	lib.DatatypeDefinitions = append(lib.DatatypeDefinitions, dt)
	return dt, evMap
}

func newReqTableAttr(stage *models.Stage, name, id string, dt *models.DatatypeDefinition, rank int, creationTime string) *models.AttributeDefinition {
	return (&models.AttributeDefinition{
		Name:        name,
		Identifier:  id,
		Datatype:    dt,
		IsEditable:  true,
		ShowInTable: true,
		Rank:        rank,
		LastChange:  creationTime,
	}).Stage(stage)
}

func addEnumVal(stage *models.Stage, soName string, ad *models.AttributeDefinition, ev *models.EnumValue) *models.AttributeValue {
	return (&models.AttributeValue{
		Name:       soName + "." + ad.Name,
		Definition: ad,
		EnumValues: []*models.EnumValue{ev},
	}).Stage(stage)
}

func addBoolVal(stage *models.Stage, soName string, ad *models.AttributeDefinition, v bool) *models.AttributeValue {
	return (&models.AttributeValue{
		Name:       soName + "." + ad.Name,
		Definition: ad,
		BoolValue:  v,
	}).Stage(stage)
}

func addIntVal(stage *models.Stage, soName string, ad *models.AttributeDefinition, v int) *models.AttributeValue {
	return (&models.AttributeValue{
		Name:       soName + "." + ad.Name,
		Definition: ad,
		IntValue:   v,
	}).Stage(stage)
}

func addRealVal(stage *models.Stage, soName string, ad *models.AttributeDefinition, v float64) *models.AttributeValue {
	return (&models.AttributeValue{
		Name:       soName + "." + ad.Name,
		Definition: ad,
		RealValue:  v,
	}).Stage(stage)
}

func addHeadingObj(stage *models.Stage, lib *models.Library, s *reqStdSchema, name, chapterName, text string) *models.SpecObject {
	so := (&models.SpecObject{
		Name:        name,
		Type:        s.sotHeading,
		ChapterName: chapterName,
		Text:        text,
	}).Stage(stage)
	so.SetLayoutDirection(models.Horizontal)
	lib.SpecObjects = append(lib.SpecObjects, so)
	return so
}

func addReqObj(stage *models.Stage, lib *models.Library, sot *models.SpecObjectType, puid, text string, vals ...*models.AttributeValue) *models.SpecObject {
	so := (&models.SpecObject{
		Name:   puid,
		PUID:   puid,
		Type:   sot,
		Text:   text,
		Values: vals,
	}).Stage(stage)
	lib.SpecObjects = append(lib.SpecObjects, so)
	return so
}

func addHierNode(stage *models.Stage, so *models.SpecObject, children ...*models.SpecHierarchy) *models.SpecHierarchy {
	return (&models.SpecHierarchy{
		Name:                   so.Name,
		IsEditable:             true,
		IsChildrenNodeExpanded: len(children) > 0,
		Object:                 so,
		Children:               children,
	}).Stage(stage)
}

func addSpecRel(stage *models.Stage, lib *models.Library, name string, relType *models.SpecRelationType, src, dst *models.SpecObject) *models.SpecRelation {
	sr := (&models.SpecRelation{
		Name:   name,
		Type:   relType,
		Source: src,
		Target: dst,
	}).Stage(stage)
	lib.SpecRelations = append(lib.SpecRelations, sr)
	return sr
}

func populateDiagramShapes(stage *models.Stage, diag *models.DiagramReq, objs []*models.SpecObject, rels []*models.SpecRelation, styleFn func(*models.SpecObject, *models.SpecObjectShape)) {
	visible := make(map[*models.SpecObject]bool, len(objs))
	for _, so := range objs {
		visible[so] = true
		sh := (&models.SpecObjectShape{
			Name:       so.Name + "-" + diag.Name,
			SpecObject: so,
		}).Stage(stage)
		sh.SetReceiver(sh)
		sh.SetWidth(diag.GetDefaultBoxWidth())
		sh.SetHeight(diag.GetDefaultBoxHeigth())
		if styleFn != nil {
			styleFn(so, sh)
		}
		diag.SpecObject_Shapes = append(diag.SpecObject_Shapes, sh)
	}
	for _, rel := range rels {
		if !visible[rel.Source] || !visible[rel.Target] {
			continue
		}
		rsh := (&models.SpecRelationShape{
			Name:         rel.Name + "-" + diag.Name,
			SpecRelation: rel,
			Start:        rel.Source,
			End:          rel.Target,
		}).Stage(stage)
		diag.SpecRelation_Shapes = append(diag.SpecRelation_Shapes, rsh)
	}
}

func settleAndWriteReqStage(t *testing.T, stage *models.Stage, outPath string) {
	t.Helper()
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()

	mux := http.NewServeMux()
	models.NewStager(mux, stage, nil)
	stage.Commit()

	stage.SetGongMarshallingMode(models.GongMarshallingNormal)
	if err := os.Remove(outPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("failed removing %s: %v", outPath, err)
	}
	stage.MarshallFile(outPath)
}

// 1. Simple 1: Zero-Trust OAuth2 / MFA Authentication Service SRS
func buildSimpleAuthServiceSRS() *models.Stage {
	stage := models.NewStage("simple_auth_service_srs")
	ts := "2026-12-09T09:00:00Z"

	lib := (&models.Library{
		Name:                         "Zero-Trust OAuth2 & FIDO2 MFA Auth Service SRS",
		Description:                  "OMG ReqIF 1.2 Software Requirements Specification for an enterprise Zero-Trust OAuth 2.1 and WebAuthn MFA Identity Service.",
		Identifier:                   "_reqif_hdr_zero_trust_auth",
		Title:                        "Zero-Trust OAuth 2.1 / FIDO2 Authentication Service SRS",
		Comment:                      "Covers PKCE S256 token issuance, DPoP sender-constrained tokens, WebAuthn MFA step-up, and refresh token replay revocation.",
		CreationTime:                 ts,
		RepositoryID:                 "repo-sec-auth-001",
		ReqIFToolID:                  "Gong ReqIF DSM",
		ReqIFVersion:                 "1.0",
		SourceToolID:                 "Gong ReqIF DSM",
		IsRootLibrary:                true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:    true,
		IsSpecRelationsNodeExpanded:  true,
		IsDiagramsNodeExpanded:       true,
	}).Stage(stage)
	lib.IsExpanded = true

	s := initReqStdSchema(stage, lib, ts)

	dtPrio, evPrio := newReqEnumDatatype(stage, lib, "T_Priority", "_dt_prio", ts, []struct{ name, color string }{
		{"Critical", "Crimson"},
		{"High", "Navy"},
		{"Medium", "Sea_Green"},
	})
	dtStatus, evStatus := newReqEnumDatatype(stage, lib, "T_Status", "_dt_status", ts, []struct{ name, color string }{
		{"Approved", "Sea_Green"},
		{"Reviewed", "Navy"},
		{"Draft", "Amber"},
	})
	dtVerif, evVerif := newReqEnumDatatype(stage, lib, "T_Verification", "_dt_verif", ts, []struct{ name, color string }{
		{"Test", "Navy"},
		{"Analysis", "Sea_Green"},
		{"Inspection", "Amber"},
	})

	adPrio := newReqTableAttr(stage, "Priority", "_ad_prio", dtPrio, 3, ts)
	adStatus := newReqTableAttr(stage, "Status", "_ad_status", dtStatus, 4, ts)
	adVerif := newReqTableAttr(stage, "VerificationMethod", "_ad_verif", dtVerif, 5, ts)

	sotReq := (&models.SpecObjectType{
		Name:           "Security Requirement",
		Identifier:     "_sot_sec_req",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adPrio, adStatus, adVerif},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	lib.SpecObjectTypes = append(lib.SpecObjectTypes, sotReq)

	sec1 := addHeadingObj(stage, lib, s, "SEC-1", "OAuth 2.1 & Sender-Constrained Token Issuance",
		"Requirements governing authorization code grant, PKCE S256 verification, and short-lived cryptographic access tokens.")
	sec2 := addHeadingObj(stage, lib, s, "SEC-2", "Phishing-Resistant MFA & Session Revocation",
		"Requirements governing FIDO2/WebAuthn passkey step-up authentication, token family rotation, and tamper-evident audit logging.")

	r1 := addReqObj(stage, lib, sotReq, "AUTH-REQ-001",
		"The Identity Service shall enforce OAuth 2.1 Authorization Code Flow with mandatory PKCE S256 code-challenge verification for all public and confidential clients.",
		addEnumVal(stage, "AUTH-REQ-001", adPrio, evPrio["Critical"]),
		addEnumVal(stage, "AUTH-REQ-001", adStatus, evStatus["Approved"]),
		addEnumVal(stage, "AUTH-REQ-001", adVerif, evVerif["Test"]),
	)
	r2 := addReqObj(stage, lib, sotReq, "AUTH-REQ-002",
		"The Token Endpoint shall sign JWT access tokens with Ed25519 or ES256 keys and enforce a maximum access-token TTL of 300 seconds.",
		addEnumVal(stage, "AUTH-REQ-002", adPrio, evPrio["High"]),
		addEnumVal(stage, "AUTH-REQ-002", adStatus, evStatus["Approved"]),
		addEnumVal(stage, "AUTH-REQ-002", adVerif, evVerif["Test"]),
	)
	r3 := addReqObj(stage, lib, sotReq, "AUTH-REQ-003",
		"The Resource Gateway and Identity Service shall bind access tokens to client asymmetric proof-of-possession keys per RFC 9449 (DPoP).",
		addEnumVal(stage, "AUTH-REQ-003", adPrio, evPrio["High"]),
		addEnumVal(stage, "AUTH-REQ-003", adStatus, evStatus["Reviewed"]),
		addEnumVal(stage, "AUTH-REQ-003", adVerif, evVerif["Test"]),
	)
	r4 := addReqObj(stage, lib, sotReq, "AUTH-REQ-004",
		"The Identity Service shall require W3C WebAuthn Level 2 / FIDO2 hardware or platform passkey assertion before granting privileged administrative scopes.",
		addEnumVal(stage, "AUTH-REQ-004", adPrio, evPrio["Critical"]),
		addEnumVal(stage, "AUTH-REQ-004", adStatus, evStatus["Approved"]),
		addEnumVal(stage, "AUTH-REQ-004", adVerif, evVerif["Test"]),
	)
	r5 := addReqObj(stage, lib, sotReq, "AUTH-REQ-005",
		"Upon detecting reuse of an already-rotated refresh token, the Identity Service shall revoke the entire refresh-token family within 500 ms.",
		addEnumVal(stage, "AUTH-REQ-005", adPrio, evPrio["Critical"]),
		addEnumVal(stage, "AUTH-REQ-005", adStatus, evStatus["Approved"]),
		addEnumVal(stage, "AUTH-REQ-005", adVerif, evVerif["Test"]),
	)
	r6 := addReqObj(stage, lib, sotReq, "AUTH-REQ-006",
		"The Identity Service shall emit hash-chained structured security audit records for every authentication, MFA challenge, and revocation event.",
		addEnumVal(stage, "AUTH-REQ-006", adPrio, evPrio["Medium"]),
		addEnumVal(stage, "AUTH-REQ-006", adStatus, evStatus["Approved"]),
		addEnumVal(stage, "AUTH-REQ-006", adVerif, evVerif["Inspection"]),
	)

	rel1 := addSpecRel(stage, lib, "REL-AUTH-01", s.srtRefines, r1, sec1)
	rel2 := addSpecRel(stage, lib, "REL-AUTH-02", s.srtDerives, r2, r1)
	rel3 := addSpecRel(stage, lib, "REL-AUTH-03", s.srtSatisfies, r3, r1)
	rel4 := addSpecRel(stage, lib, "REL-AUTH-04", s.srtRefines, r4, sec2)
	rel5 := addSpecRel(stage, lib, "REL-AUTH-05", s.srtSatisfies, r5, r4)
	rel6 := addSpecRel(stage, lib, "REL-AUTH-06", s.srtDerives, r6, r5)

	shSec1 := addHierNode(stage, sec1,
		addHierNode(stage, r1, addHierNode(stage, r2)),
		addHierNode(stage, r3),
	)
	shSec2 := addHierNode(stage, sec2,
		addHierNode(stage, r4, addHierNode(stage, r5)),
		addHierNode(stage, r6),
	)

	spec := (&models.Specification{
		Name:                    "SRS-AUTH-001",
		Identifier:              "_spec_auth_001",
		Description:             "Zero-Trust OAuth 2.1 & FIDO2 MFA Service Software Requirements Specification",
		Type:                    s.sptSRS,
		Children:                []*models.SpecHierarchy{shSec1, shSec2},
		IsChildrenNodeExpanded:  true,
		IsNodeExpanded:          true,
		IsSelected:              true,
		IsWithHeadingNumbering:  true,
		LastChange:              ts,
	}).Stage(stage)
	lib.Specifications = append(lib.Specifications, spec)

	diag := (&models.DiagramReq{
		Name:                      "Zero-Trust Auth Requirements & Traceability",
		Description:               "Hierarchical breakdown and satisfaction/derivation traceability for OAuth 2.1 and FIDO2 MFA.",
		IsChecked:                 true,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag)

	populateDiagramShapes(stage, diag,
		[]*models.SpecObject{sec1, r1, r2, r3, sec2, r4, r5, r6},
		[]*models.SpecRelation{rel1, rel2, rel3, rel4, rel5, rel6},
		nil,
	)

	return stage
}

// 2. Simple 2: Avionics Heated Pitot-Static Air Data Probe Specification
func buildSimplePitotProbeSpec() *models.Stage {
	stage := models.NewStage("simple_pitot_probe_spec")
	ts := "2026-12-09T09:30:00Z"

	lib := (&models.Library{
		Name:                         "Avionics Heated Pitot-Static Air Data Probe Spec",
		Description:                  "Equipment specification for a commercial transport heated Pitot-Static probe compliant with RTCA DO-160G and SAE AS8006.",
		Identifier:                   "_reqif_hdr_pitot_probe",
		Title:                        "Heated Pitot-Static Air Data Probe Equipment Specification",
		Comment:                      "Covers DO-160G icing/lightning environmental qualification, de-icing heater regulation, pneumatic accuracy, and ARINC 429 BIT telemetry.",
		CreationTime:                 ts,
		RepositoryID:                 "repo-avio-pitot-002",
		ReqIFToolID:                  "Gong ReqIF DSM",
		ReqIFVersion:                 "1.0",
		SourceToolID:                 "Gong ReqIF DSM",
		IsRootLibrary:                true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:    true,
		IsSpecRelationsNodeExpanded:  true,
		IsDiagramsNodeExpanded:       true,
	}).Stage(stage)
	lib.IsExpanded = true

	s := initReqStdSchema(stage, lib, ts)

	dtDal, evDal := newReqEnumDatatype(stage, lib, "T_FDAL", "_dt_fdal", ts, []struct{ name, color string }{
		{"FDAL-A", "Crimson"},
		{"FDAL-B", "Navy"},
		{"FDAL-C", "Sea_Green"},
	})
	dtVerif, evVerif := newReqEnumDatatype(stage, lib, "T_QualificationMethod", "_dt_qual_method", ts, []struct{ name, color string }{
		{"Icing Wind Tunnel", "Crimson"},
		{"DO-160G Environmental Rig", "Navy"},
		{"Aero Calibration Tunnel", "Sea_Green"},
		{"Avionics Bus Integration Test", "Amber"},
	})

	adDal := newReqTableAttr(stage, "FDAL", "_ad_fdal", dtDal, 3, ts)
	adVerif := newReqTableAttr(stage, "QualificationMethod", "_ad_qual", dtVerif, 4, ts)
	adSafety := newReqTableAttr(stage, "SafetyCritical", "_ad_safety_crit", s.dtBool, 5, ts)

	sotReq := (&models.SpecObjectType{
		Name:           "Equipment Requirement",
		Identifier:     "_sot_equip_req",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adDal, adVerif, adSafety},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	lib.SpecObjectTypes = append(lib.SpecObjectTypes, sotReq)

	sec1 := addHeadingObj(stage, lib, s, "SEC-1", "DO-160G Environmental & De-Icing Power",
		"Anti-icing thermal performance, self-regulating 28 VDC heater control, and Zone 1A lightning survivability.")
	sec2 := addHeadingObj(stage, lib, s, "SEC-2", "Pneumatic Total & Static Pressure Accuracy",
		"Aerodynamic pressure accuracy across Mach and Angle-of-Attack flight envelope and water ingestion drainage.")
	sec3 := addHeadingObj(stage, lib, s, "SEC-3", "ARINC 429 Air Data & Heater BIT Interface",
		"Digital air-data output labels, refresh rates, and Built-In Test heater fault annunciation.")

	p1 := addReqObj(stage, lib, sotReq, "PITOT-REQ-001",
		"The Pitot-Static probe shall remain ice-free down to -55 C ambient temperature at Liquid Water Content 2.0 g/m3 per CS-25 Appendix C.",
		addEnumVal(stage, "PITOT-REQ-001", adDal, evDal["FDAL-A"]),
		addEnumVal(stage, "PITOT-REQ-001", adVerif, evVerif["Icing Wind Tunnel"]),
		addBoolVal(stage, "PITOT-REQ-001", adSafety, true),
	)
	p2 := addReqObj(stage, lib, sotReq, "PITOT-REQ-002",
		"The dual-element 28 VDC PTC heater shall limit steady-state power draw to <= 220 W in flight and <= 65 W on ground weight-on-wheels.",
		addEnumVal(stage, "PITOT-REQ-002", adDal, evDal["FDAL-A"]),
		addEnumVal(stage, "PITOT-REQ-002", adVerif, evVerif["DO-160G Environmental Rig"]),
		addBoolVal(stage, "PITOT-REQ-002", adSafety, true),
	)
	p3 := addReqObj(stage, lib, sotReq, "PITOT-REQ-003",
		"The probe housing and heater feedthrough filters shall withstand DO-160G Section 23 Category A3H3L3 direct lightning attachment (200 kA peak).",
		addEnumVal(stage, "PITOT-REQ-003", adDal, evDal["FDAL-A"]),
		addEnumVal(stage, "PITOT-REQ-003", adVerif, evVerif["DO-160G Environmental Rig"]),
		addBoolVal(stage, "PITOT-REQ-003", adSafety, true),
	)
	p4 := addReqObj(stage, lib, sotReq, "PITOT-REQ-004",
		"Total pressure (Pt) measurement error shall not exceed +/- 0.35 hPa from Mach 0.10 to Mach 0.88 across -15 deg to +25 deg Angle of Attack.",
		addEnumVal(stage, "PITOT-REQ-004", adDal, evDal["FDAL-A"]),
		addEnumVal(stage, "PITOT-REQ-004", adVerif, evVerif["Aero Calibration Tunnel"]),
		addBoolVal(stage, "PITOT-REQ-004", adSafety, true),
	)
	p5 := addReqObj(stage, lib, sotReq, "PITOT-REQ-005",
		"Dual baffled drain orifices shall evacuate ingested rain at >= 400 g/m3 without degrading static pressure accuracy beyond +/- 0.20 hPa.",
		addEnumVal(stage, "PITOT-REQ-005", adDal, evDal["FDAL-B"]),
		addEnumVal(stage, "PITOT-REQ-005", adVerif, evVerif["Aero Calibration Tunnel"]),
		addBoolVal(stage, "PITOT-REQ-005", adSafety, true),
	)
	p6 := addReqObj(stage, lib, sotReq, "PITOT-REQ-006",
		"The integrated Air Data Module shall transmit ARINC 429 labels 203 (Altitude), 206 (CAS), and 205 (Mach) at 32 Hz high-speed bus rate.",
		addEnumVal(stage, "PITOT-REQ-006", adDal, evDal["FDAL-A"]),
		addEnumVal(stage, "PITOT-REQ-006", adVerif, evVerif["Avionics Bus Integration Test"]),
		addBoolVal(stage, "PITOT-REQ-006", adSafety, true),
	)
	p7 := addReqObj(stage, lib, sotReq, "PITOT-REQ-007",
		"The heater current monitor shall flag open-circuit or over-current faults on ARINC 429 label 270 within 250 ms.",
		addEnumVal(stage, "PITOT-REQ-007", adDal, evDal["FDAL-B"]),
		addEnumVal(stage, "PITOT-REQ-007", adVerif, evVerif["Avionics Bus Integration Test"]),
		addBoolVal(stage, "PITOT-REQ-007", adSafety, true),
	)

	rel1 := addSpecRel(stage, lib, "REL-PITOT-01", s.srtDerives, p2, p1)
	rel2 := addSpecRel(stage, lib, "REL-PITOT-02", s.srtRefines, p3, sec1)
	rel3 := addSpecRel(stage, lib, "REL-PITOT-03", s.srtRefines, p5, p4)
	rel4 := addSpecRel(stage, lib, "REL-PITOT-04", s.srtSatisfies, p6, p4)
	rel5 := addSpecRel(stage, lib, "REL-PITOT-05", s.srtDerives, p7, p2)
	rel6 := addSpecRel(stage, lib, "REL-PITOT-06", s.srtRefines, p7, p6)

	spec := (&models.Specification{
		Name:        "EQS-PITOT-160G",
		Identifier:  "_spec_pitot_160g",
		Description: "Avionics Heated Pitot-Static Probe Equipment Specification",
		Type:        s.sptSRS,
		Children: []*models.SpecHierarchy{
			addHierNode(stage, sec1, addHierNode(stage, p1, addHierNode(stage, p2)), addHierNode(stage, p3)),
			addHierNode(stage, sec2, addHierNode(stage, p4, addHierNode(stage, p5))),
			addHierNode(stage, sec3, addHierNode(stage, p6), addHierNode(stage, p7)),
		},
		IsChildrenNodeExpanded: true,
		IsNodeExpanded:         true,
		IsSelected:             true,
		IsWithHeadingNumbering: true,
		LastChange:             ts,
	}).Stage(stage)
	lib.Specifications = append(lib.Specifications, spec)

	diag := (&models.DiagramReq{
		Name:                      "Pitot-Static Probe Requirements & Traceability",
		Description:               "Environmental anti-icing, pneumatic accuracy, and ARINC 429 BIT requirement traceability.",
		IsChecked:                 true,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag)

	populateDiagramShapes(stage, diag,
		[]*models.SpecObject{sec1, p1, p2, p3, sec2, p4, p5, sec3, p6, p7},
		[]*models.SpecRelation{rel1, rel2, rel3, rel4, rel5, rel6},
		nil,
	)

	return stage
}

// 3. Complex 1: EUROCAE ED-153 SWAL-3 ATC Multi-Radar Surveillance Tracker Specification
func buildEurocaeEd153Surveillance() *models.Stage {
	stage := models.NewStage("eurocae_ed153_surveillance")
	ts := "2026-12-09T10:00:00Z"

	lib := (&models.Library{
		Name:                         "EUROCAE ED-153 SWAL-3 ATC Multi-Radar Surveillance Tracker Spec",
		Description:                  "System & Software Assurance Level 3 (SWAL-3) requirements for an En-Route / TMA Multi-Sensor Surveillance Data Processing System (SDPS / ARTAS class).",
		Identifier:                   "_reqif_hdr_ed153_sdps",
		Title:                        "EUROCAE ED-153 ATC Multi-Sensor Surveillance Tracker Specification",
		Comment:                      "Covers ASTERIX Cat 048/021 ingestion, IMM multi-radar fusion accuracy, STCA/MSAW/APW safety nets, and Cat 062 / SWIM distribution.",
		CreationTime:                 ts,
		RepositoryID:                 "repo-atm-ed153-sdps",
		ReqIFToolID:                  "Gong ReqIF DSM",
		ReqIFVersion:                 "1.0",
		SourceToolID:                 "Gong ReqIF DSM",
		IsRootLibrary:                true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:    true,
		IsSpecRelationsNodeExpanded:  true,
		IsDiagramsNodeExpanded:       true,
	}).Stage(stage)
	lib.IsExpanded = true

	s := initReqStdSchema(stage, lib, ts)

	dtSwal, evSwal := newReqEnumDatatype(stage, lib, "T_ED153_SWAL", "_dt_swal", ts, []struct{ name, color string }{
		{"SWAL-2", "Crimson"},
		{"SWAL-3", "Navy"},
		{"SWAL-4", "Sea_Green"},
	})
	dtStatus, evStatus := newReqEnumDatatype(stage, lib, "T_LifecycleStatus", "_dt_lc_status", ts, []struct{ name, color string }{
		{"Validated Baseline", "Sea_Green"},
		{"CCB Approved", "Navy"},
	})
	dtVerif, evVerif := newReqEnumDatatype(stage, lib, "T_SDPS_Verification", "_dt_sdps_verif", ts, []struct{ name, color string }{
		{"Recorded Live Radar Replay", "Crimson"},
		{"Monte-Carlo Trajectory Sim", "Navy"},
		{"Dual-LAN Failover Bench", "Sea_Green"},
		{"Formal Timing & Load Test", "Amber"},
	})

	adSwal := newReqTableAttr(stage, "ED153_SWAL", "_ad_swal", dtSwal, 3, ts)
	adStatus := newReqTableAttr(stage, "Status", "_ad_lc_status", dtStatus, 4, ts)
	adVerif := newReqTableAttr(stage, "VerificationMethod", "_ad_sdps_verif", dtVerif, 5, ts)
	adLatency := newReqTableAttr(stage, "MaxLatencySec", "_ad_max_lat_s", s.dtReal, 6, ts)

	sotSys := (&models.SpecObjectType{
		Name:           "SDPS System Requirement",
		Identifier:     "_sot_sdps_sys",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adSwal, adStatus, adVerif, adLatency},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	sotSafetyNet := (&models.SpecObjectType{
		Name:           "Safety Net Requirement",
		Identifier:     "_sot_safety_net",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adSwal, adStatus, adVerif, adLatency},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	lib.SpecObjectTypes = append(lib.SpecObjectTypes, sotSys, sotSafetyNet)

	sec1 := addHeadingObj(stage, lib, s, "SEC-1", "System Context & Multi-Sensor ASTERIX Ingestion",
		"Multi-radar PSR/SSR Mode-S, WAM, and ADS-B ASTERIX input processing and online systematic bias registration.")
	sec2 := addHeadingObj(stage, lib, s, "SEC-2", "IMM Multi-Sensor Track Fusion & Kinematics",
		"Interacting Multiple Model horizontal/vertical state estimation, turn acceleration tracking, and false-track suppression.")
	sec3 := addHeadingObj(stage, lib, s, "SEC-3", "Safety Nets Alerting (STCA, MSAW & APW)",
		"Short-Term Conflict Alert, Minimum Safe Altitude Warning, and Area Proximity Warning look-ahead alerting.")
	sec4 := addHeadingObj(stage, lib, s, "SEC-4", "ASTERIX Cat 062 Distribution, SWIM & Failover",
		"System Track Data CWP distribution, end-to-end processing latency, hot-standby failover, and SWIM health telemetry.")

	mkSys := func(puid, text, swal, verif string, lat float64) *models.SpecObject {
		return addReqObj(stage, lib, sotSys, puid, text,
			addEnumVal(stage, puid, adSwal, evSwal[swal]),
			addEnumVal(stage, puid, adStatus, evStatus["Validated Baseline"]),
			addEnumVal(stage, puid, adVerif, evVerif[verif]),
			addRealVal(stage, puid, adLatency, lat),
		)
	}
	mkSaf := func(puid, text, swal, verif string, lat float64) *models.SpecObject {
		return addReqObj(stage, lib, sotSafetyNet, puid, text,
			addEnumVal(stage, puid, adSwal, evSwal[swal]),
			addEnumVal(stage, puid, adStatus, evStatus["CCB Approved"]),
			addEnumVal(stage, puid, adVerif, evVerif[verif]),
			addRealVal(stage, puid, adLatency, lat),
		)
	}

	r01 := mkSys("SURV-SYS-001", "The SDPS shall simultaneously ingest surveillance streams from up to 32 PSR/SSR Mode-S radars, 8 WAM clusters, and 64 ADS-B ground receivers for >= 4,500 active flights.", "SWAL-3", "Formal Timing & Load Test", 0.050)
	r02 := mkSys("SURV-SYS-002", "The Sensor Front-End shall decode EUROCONTROL ASTERIX Cat 048 v1.30 (Monoradar) and Cat 021 v2.6 (ADS-B) messages over dual-redundant IP multicast feeds with zero packet drop.", "SWAL-3", "Recorded Live Radar Replay", 0.025)
	r03 := mkSys("SURV-SYS-003", "The Registration Filter shall continuously estimate and compensate per-sensor range gain, azimuth bias, and UTC time-stamping offset within +/- 15 m and +/- 0.02 deg.", "SWAL-3", "Recorded Live Radar Replay", 1.000)

	r04 := mkSys("SURV-TRK-004", "The Tracker Core shall maintain a 3D Interacting Multiple Model (IMM) filter combining Constant-Velocity, Coordinated-Turn, and Vertical-Rate modes per system track.", "SWAL-3", "Monte-Carlo Trajectory Sim", 0.120)
	r05 := mkSys("SURV-TRK-005", "Fused horizontal track RMS position error in en-route dual-Mode-S coverage shall not exceed 0.10 NM in uniform flight and 0.22 NM during 3.0 deg/s turns.", "SWAL-3", "Monte-Carlo Trajectory Sim", 0.120)
	r06 := mkSys("SURV-TRK-006", "Fused barometric Flight Level and Mode-S Downlinked Aircraft Parameter (DAP) vertical rate accuracy shall converge within +/- 200 ft/min inside 5.0 s of climb/descent initiation.", "SWAL-3", "Recorded Live Radar Replay", 0.150)
	r07 := mkSys("SURV-TRK-007", "Multi-hypothesis plot-to-track association shall keep false system-track initiation probability below 1.0e-5 per radar revolution in high-clutter TMA environments.", "SWAL-3", "Recorded Live Radar Replay", 0.150)

	r08 := mkSaf("SURV-SAF-008", "The STCA server shall evaluate linear and turning conflict probes across all controlled track pairs and trigger CWP conflict alerts up to 120 s prior to 5 NM / 1000 ft separation loss.", "SWAL-2", "Recorded Live Radar Replay", 0.500)
	r09 := mkSaf("SURV-SAF-009", "The MSAW server shall project 3D track vectors 60 s ahead against a 30 m Digital Terrain & Obstacle Model adjusted by local QNH barometric setting.", "SWAL-2", "Monte-Carlo Trajectory Sim", 0.500)
	r10 := mkSaf("SURV-SAF-010", "The Area Proximity Warning (APW) function shall alert controllers 90 s prior to unauthorized penetration of active AIXM 5.1 military restricted volumes.", "SWAL-3", "Monte-Carlo Trajectory Sim", 0.500)
	r11 := mkSaf("SURV-SAF-011", "Mode-S Selected Altitude (MCP/FCU) DAP filtering shall suppress level-off STCA nuisance alerts to <= 2.0% of genuine conflict alerts in TMA peak traffic.", "SWAL-3", "Recorded Live Radar Replay", 0.250)

	r12 := mkSys("SURV-INT-012", "The Distribution Manager shall broadcast ASTERIX Cat 062 v1.19 System Track Data records to subscribed Controller Working Positions at 1.0 s TMA and 4.0 s En-Route intervals.", "SWAL-3", "Formal Timing & Load Test", 0.350)
	r13 := mkSys("SURV-INT-013", "End-to-end 99th-percentile latency from sensor plot reception to ASTERIX Cat 062 transmission on the CWP LAN shall not exceed 0.350 seconds.", "SWAL-3", "Formal Timing & Load Test", 0.350)
	r14 := mkSys("SURV-INT-014", "Active/Hot-Standby tracker nodes shall complete automatic switchover within 0.500 s upon primary heartbeat failure while preserving 100% of unique System Track Numbers.", "SWAL-2", "Dual-LAN Failover Bench", 0.500)
	r15 := mkSys("SURV-INT-015", "The SDPS shall publish sensor coverage maps and tracker degradation status at 1 Hz over SWIM Yellow Profile AMQP 1.0 endpoints.", "SWAL-4", "Dual-LAN Failover Bench", 1.000)

	rels := []*models.SpecRelation{
		addSpecRel(stage, lib, "REL-SDPS-01", s.srtRefines, r02, r01),
		addSpecRel(stage, lib, "REL-SDPS-02", s.srtDerives, r03, r01),
		addSpecRel(stage, lib, "REL-SDPS-03", s.srtDerives, r04, r02),
		addSpecRel(stage, lib, "REL-SDPS-04", s.srtDerives, r04, r03),
		addSpecRel(stage, lib, "REL-SDPS-05", s.srtRefines, r05, r04),
		addSpecRel(stage, lib, "REL-SDPS-06", s.srtRefines, r06, r04),
		addSpecRel(stage, lib, "REL-SDPS-07", s.srtDerives, r07, r04),
		addSpecRel(stage, lib, "REL-SDPS-08", s.srtDerives, r08, r05),
		addSpecRel(stage, lib, "REL-SDPS-09", s.srtDerives, r08, r06),
		addSpecRel(stage, lib, "REL-SDPS-10", s.srtDerives, r09, r06),
		addSpecRel(stage, lib, "REL-SDPS-11", s.srtDerives, r10, r05),
		addSpecRel(stage, lib, "REL-SDPS-12", s.srtRefines, r11, r08),
		addSpecRel(stage, lib, "REL-SDPS-13", s.srtSatisfies, r12, r04),
		addSpecRel(stage, lib, "REL-SDPS-14", s.srtRefines, r13, r12),
		addSpecRel(stage, lib, "REL-SDPS-15", s.srtDerives, r14, r12),
		addSpecRel(stage, lib, "REL-SDPS-16", s.srtDerives, r15, r01),
	}

	spec := (&models.Specification{
		Name:        "SPEC-ED153-SDPS-001",
		Identifier:  "_spec_ed153_sdps",
		Description: "EUROCAE ED-153 SWAL-3 ATC Multi-Sensor Surveillance Tracker System Specification",
		Type:        s.sptSRS,
		Children: []*models.SpecHierarchy{
			addHierNode(stage, sec1, addHierNode(stage, r01, addHierNode(stage, r02), addHierNode(stage, r03))),
			addHierNode(stage, sec2, addHierNode(stage, r04, addHierNode(stage, r05), addHierNode(stage, r06), addHierNode(stage, r07))),
			addHierNode(stage, sec3, addHierNode(stage, r08, addHierNode(stage, r11)), addHierNode(stage, r09), addHierNode(stage, r10)),
			addHierNode(stage, sec4, addHierNode(stage, r12, addHierNode(stage, r13), addHierNode(stage, r14)), addHierNode(stage, r15)),
		},
		IsChildrenNodeExpanded: true,
		IsNodeExpanded:         true,
		IsSelected:             true,
		IsWithHeadingNumbering: true,
		LastChange:             ts,
	}).Stage(stage)
	lib.Specifications = append(lib.Specifications, spec)

	styleSafety := func(so *models.SpecObject, sh *models.SpecObjectShape) {
		if so.Type == sotSafetyNet {
			sh.SetIsPresentationOverridden(true)
			sh.SetColor("#fef2f2")
			sh.SetFillOpacity(1.0)
			sh.SetStroke("#dc2626")
			sh.SetStrokeWidth(1.8)
			sh.SetStrokeOpacity(1.0)
			sh.SetRX(8)
		}
	}

	diag1 := (&models.DiagramReq{
		Name:                      "1. Core Track Fusion to Safety Nets & Cat 062 Traceability",
		Description:               "End-to-end derivation from ASTERIX ingestion and IMM fusion to STCA/MSAW safety nets and Cat 062 distribution.",
		IsChecked:                 true,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	diag2 := (&models.DiagramReq{
		Name:                      "2. Full ED-153 SDPS Specification Chapter Breakdown",
		Description:               "Complete 4-chapter, 15-requirement EUROCAE ED-153 specification hierarchy.",
		IsChecked:                 false,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag1, diag2)

	populateDiagramShapes(stage, diag1,
		[]*models.SpecObject{r01, r02, r03, r04, r05, r06, r08, r09, r11, r12, r13, r14},
		rels,
		styleSafety,
	)
	populateDiagramShapes(stage, diag2,
		[]*models.SpecObject{sec1, r01, r02, r03, sec2, r04, r05, r06, r07, sec3, r08, r09, r10, r11, sec4, r12, r13, r14, r15},
		rels,
		styleSafety,
	)

	return stage
}

// 4. Complex 2: RTCA DO-178C DAL-A Primary Flight Control High-Level & Safety Monitor SRS
func buildDo178cFlightControlSRS() *models.Stage {
	stage := models.NewStage("do178c_flight_control_srs")
	ts := "2026-12-09T10:30:00Z"

	lib := (&models.Library{
		Name:                         "DO-178C DAL-A Primary Flight Control Computer (PFCC) SRS",
		Description:                  "RTCA DO-178C Design Assurance Level A High-Level Software Requirements (HLR) and Command/Monitor Derived Safety Requirements for a Fly-By-Wire Primary Flight Control Computer.",
		Identifier:                   "_reqif_hdr_do178c_pfcc",
		Title:                        "DO-178C DAL-A Primary Flight Control Software Requirements Specification",
		Comment:                      "Traces ARP4761 System Safety Goals to 100 Hz Control Law HLRs and Cross-Channel Voter / Servo-Valve Monitor Derived Requirements.",
		CreationTime:                 ts,
		RepositoryID:                 "repo-fbw-pfcc-dala",
		ReqIFToolID:                  "Gong ReqIF DSM",
		ReqIFVersion:                 "1.0",
		SourceToolID:                 "Gong ReqIF DSM",
		IsRootLibrary:                true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:    true,
		IsSpecRelationsNodeExpanded:  true,
		IsDiagramsNodeExpanded:       true,
	}).Stage(stage)
	lib.IsExpanded = true

	s := initReqStdSchema(stage, lib, ts)

	dtDal, evDal := newReqEnumDatatype(stage, lib, "T_DO178C_DAL", "_dt_dal", ts, []struct{ name, color string }{
		{"DAL-A", "Crimson"},
		{"DAL-B", "Navy"},
	})
	dtVerif, evVerif := newReqEnumDatatype(stage, lib, "T_DO178C_Verification", "_dt_do178c_verif", ts, []struct{ name, color string }{
		{"MC/DC Host & Target Test", "Crimson"},
		{"Iron-Bird HIL Rig Test", "Navy"},
		{"DO-333 Formal Proof", "Sea_Green"},
		{"WCET Worst-Case Timing", "Amber"},
	})

	adDal := newReqTableAttr(stage, "DAL", "_ad_dal", dtDal, 3, ts)
	adVerif := newReqTableAttr(stage, "VerificationMethod", "_ad_do178c_verif", dtVerif, 4, ts)
	adDerived := newReqTableAttr(stage, "DerivedRequirement", "_ad_is_derived", s.dtBool, 5, ts)
	adBudget := newReqTableAttr(stage, "FrameBudgetUs", "_ad_frame_us", s.dtInt, 6, ts)

	sotGoal := (&models.SpecObjectType{
		Name:           "ARP4761 Safety Goal",
		Identifier:     "_sot_arp4761_sg",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adDal, adVerif},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	sotHlr := (&models.SpecObjectType{
		Name:           "DO-178C High-Level Req",
		Identifier:     "_sot_do178c_hlr",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adDal, adVerif, adDerived, adBudget},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	sotDrv := (&models.SpecObjectType{
		Name:           "Derived Monitor Req",
		Identifier:     "_sot_do178c_drv",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adDal, adVerif, adDerived, adBudget},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	lib.SpecObjectTypes = append(lib.SpecObjectTypes, sotGoal, sotHlr, sotDrv)

	sec1 := addHeadingObj(stage, lib, s, "SEC-1", "ARP4761 System Safety Goals Allocated to PFCC",
		"Catastrophic failure conditions (< 1.0e-9 per flight hour) allocated from FHA/PSSA to the Primary Flight Control Software.")
	sec2 := addHeadingObj(stage, lib, s, "SEC-2", "High-Level Control Law Software Requirements (HLR)",
		"100 Hz pitch/roll Normal Law, flight envelope protection, structural mode notch filtering, and deterministic law degradation.")
	sec3 := addHeadingObj(stage, lib, s, "SEC-3", "Cross-Channel Voter & Command/Monitor Derived Requirements",
		"Architectural COM/MON comparison, triplex sensor voting, ARINC 653 WCET partitioning, and Safety Assessment feedback per DO-178C Sec 6.3.1.")

	sg1 := addReqObj(stage, lib, sotGoal, "FCS-SG-001",
		"The PFCC shall prevent any uncommanded elevator or aileron surface hard-over exceeding 1.5 deg (Catastrophic < 1.0e-9 / FH).",
		addEnumVal(stage, "FCS-SG-001", adDal, evDal["DAL-A"]),
		addEnumVal(stage, "FCS-SG-001", adVerif, evVerif["Iron-Bird HIL Rig Test"]),
	)
	sg2 := addReqObj(stage, lib, sotGoal, "FCS-SG-002",
		"The PFCC shall maintain continuous pitch and roll controllability across dual inertial/air-data sensor faults.",
		addEnumVal(stage, "FCS-SG-002", adDal, evDal["DAL-A"]),
		addEnumVal(stage, "FCS-SG-002", adVerif, evVerif["Iron-Bird HIL Rig Test"]),
	)
	sg3 := addReqObj(stage, lib, sotGoal, "FCS-SG-003",
		"The PFCC shall prevent closed-loop servo command coupling with wing and fuselage elastic structural modes.",
		addEnumVal(stage, "FCS-SG-003", adDal, evDal["DAL-A"]),
		addEnumVal(stage, "FCS-SG-003", adVerif, evVerif["DO-333 Formal Proof"]),
	)

	mkHlr := func(puid, text, verif string, budgetUs int) *models.SpecObject {
		return addReqObj(stage, lib, sotHlr, puid, text,
			addEnumVal(stage, puid, adDal, evDal["DAL-A"]),
			addEnumVal(stage, puid, adVerif, evVerif[verif]),
			addBoolVal(stage, puid, adDerived, false),
			addIntVal(stage, puid, adBudget, budgetUs),
		)
	}
	mkDrv := func(puid, text, dal, verif string, budgetUs int) *models.SpecObject {
		return addReqObj(stage, lib, sotDrv, puid, text,
			addEnumVal(stage, puid, adDal, evDal[dal]),
			addEnumVal(stage, puid, adVerif, evVerif[verif]),
			addBoolVal(stage, puid, adDerived, true),
			addIntVal(stage, puid, adBudget, budgetUs),
		)
	}

	hlr1 := mkHlr("FCS-HLR-101", "The Control Law partition shall compute Normal Law C* pitch-rate / load-factor and roll-rate commands deterministically every 10 ms (100 Hz).", "MC/DC Host & Target Test", 2200)
	hlr2 := mkHlr("FCS-HLR-102", "Normal Law shall enforce high Angle-of-Attack (alpha-prot / alpha-max) and vertical load-factor (-1.0g to +2.5g clean) envelope limits.", "DO-333 Formal Proof", 950)
	hlr3 := mkHlr("FCS-HLR-103", "The Feedback Filter module shall apply 4th-order IIR structural notch filters at 2.4 Hz and 5.8 Hz with zero overflow saturation.", "DO-333 Formal Proof", 450)
	hlr4 := mkHlr("FCS-HLR-104", "Upon loss of two of three Air Data Reference channels, the Mode Logic shall transition bumplessly from Normal Law to Alternate Law within 30 ms.", "Iron-Bird HIL Rig Test", 350)
	hlr5 := mkHlr("FCS-HLR-105", "The Surface Command Limiter shall schedule maximum elevator deflection and rate (<= 35 deg/s) as a monotonic function of Dynamic Pressure (Qc).", "MC/DC Host & Target Test", 400)

	drv1 := mkDrv("FCS-DRV-201", "The Triplex Sensor Voter shall compute Mid-Value Selection (MVS) across ADIRU 1/2/3 and isolate any channel deviating > 1.2 deg/s for 3 consecutive frames.", "DAL-A", "MC/DC Host & Target Test", 500)
	drv2 := mkDrv("FCS-DRV-202", "The dissimilar MON lane shall cross-compare COM servo-current commands and latch hydraulic bypass solenoid off if |COM - MON| > 0.35 deg for >= 20 ms.", "DAL-A", "DO-333 Formal Proof", 600)
	drv3 := mkDrv("FCS-DRV-203", "The Actuator Loop Monitor shall compare LVDT surface position against 2nd-order actuator model prediction and trip channel passive mode within 25 ms of runaway.", "DAL-A", "Iron-Bird HIL Rig Test", 550)
	drv4 := mkDrv("FCS-DRV-204", "All DAL-A partitions shall execute with zero dynamic heap allocation and verified Worst-Case Execution Time (WCET) <= 6,500 us per 10,000 us major frame.", "DAL-A", "WCET Worst-Case Timing", 6500)
	drv5 := mkDrv("FCS-DRV-205", "The Cross-Channel Data Link (CCDL) handler shall validate IEEE CRC-32 and monotonic 16-bit frame counters on every 10 ms optical bus exchange.", "DAL-A", "MC/DC Host & Target Test", 300)
	drv6 := mkDrv("FCS-DRV-206", "Non-volatile NVM fault latches shall record channel trip cause and frame timestamp for maintenance BITE readout only when weight-on-wheels is true.", "DAL-B", "MC/DC Host & Target Test", 250)

	rels := []*models.SpecRelation{
		addSpecRel(stage, lib, "REL-FCS-01", s.srtSatisfies, hlr5, sg1),
		addSpecRel(stage, lib, "REL-FCS-02", s.srtSatisfies, hlr1, sg2),
		addSpecRel(stage, lib, "REL-FCS-03", s.srtSatisfies, hlr2, sg2),
		addSpecRel(stage, lib, "REL-FCS-04", s.srtSatisfies, hlr4, sg2),
		addSpecRel(stage, lib, "REL-FCS-05", s.srtSatisfies, hlr3, sg3),
		addSpecRel(stage, lib, "REL-FCS-06", s.srtDerives, drv1, hlr1),
		addSpecRel(stage, lib, "REL-FCS-07", s.srtDerives, drv1, hlr4),
		addSpecRel(stage, lib, "REL-FCS-08", s.srtDerives, drv2, hlr5),
		addSpecRel(stage, lib, "REL-FCS-09", s.srtSatisfies, drv2, sg1),
		addSpecRel(stage, lib, "REL-FCS-10", s.srtDerives, drv3, drv2),
		addSpecRel(stage, lib, "REL-FCS-11", s.srtDerives, drv4, hlr1),
		addSpecRel(stage, lib, "REL-FCS-12", s.srtDerives, drv4, hlr3),
		addSpecRel(stage, lib, "REL-FCS-13", s.srtDerives, drv5, drv1),
		addSpecRel(stage, lib, "REL-FCS-14", s.srtDerives, drv6, drv2),
	}

	spec := (&models.Specification{
		Name:        "SRS-PFCC-178C-DALA",
		Identifier:  "_spec_pfcc_dala",
		Description: "DO-178C DAL-A Primary Flight Control Computer Software Requirements Specification",
		Type:        s.sptSRS,
		Children: []*models.SpecHierarchy{
			addHierNode(stage, sec1, addHierNode(stage, sg1), addHierNode(stage, sg2), addHierNode(stage, sg3)),
			addHierNode(stage, sec2, addHierNode(stage, hlr1), addHierNode(stage, hlr2), addHierNode(stage, hlr3), addHierNode(stage, hlr4), addHierNode(stage, hlr5)),
			addHierNode(stage, sec3, addHierNode(stage, drv1, addHierNode(stage, drv5)), addHierNode(stage, drv2, addHierNode(stage, drv3), addHierNode(stage, drv6)), addHierNode(stage, drv4)),
		},
		IsChildrenNodeExpanded: true,
		IsNodeExpanded:         true,
		IsSelected:             true,
		IsWithHeadingNumbering: true,
		LastChange:             ts,
	}).Stage(stage)
	lib.Specifications = append(lib.Specifications, spec)

	styleTiers := func(so *models.SpecObject, sh *models.SpecObjectShape) {
		switch so.Type {
		case sotGoal:
			sh.SetIsPresentationOverridden(true)
			sh.SetColor("#fef2f2")
			sh.SetFillOpacity(1.0)
			sh.SetStroke("#dc2626")
			sh.SetStrokeWidth(1.8)
			sh.SetStrokeOpacity(1.0)
			sh.SetRX(8)
		case sotDrv:
			sh.SetIsPresentationOverridden(true)
			sh.SetColor("#ecfdf5")
			sh.SetFillOpacity(1.0)
			sh.SetStroke("#059669")
			sh.SetStrokeWidth(1.8)
			sh.SetStrokeOpacity(1.0)
			sh.SetRX(8)
		}
	}

	diag1 := (&models.DiagramReq{
		Name:                      "1. DAL-A Safety Goal -> HLR -> Derived Monitor Traceability",
		Description:               "Three-tier DO-178C / ARP4761 traceability from System Safety Goals to HLRs and COM/MON Derived Requirements.",
		IsChecked:                 true,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	diag2 := (&models.DiagramReq{
		Name:                      "2. Complete PFCC SRS Document Hierarchy",
		Description:               "Full chapter-by-chapter DO-178C SRS structure.",
		IsChecked:                 false,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag1, diag2)

	populateDiagramShapes(stage, diag1,
		[]*models.SpecObject{sg1, sg2, sg3, hlr1, hlr2, hlr3, hlr4, hlr5, drv1, drv2, drv3, drv4, drv5, drv6},
		rels,
		styleTiers,
	)
	populateDiagramShapes(stage, diag2,
		[]*models.SpecObject{sec1, sg1, sg2, sg3, sec2, hlr1, hlr2, hlr3, hlr4, hlr5, sec3, drv1, drv2, drv3, drv4, drv5, drv6},
		rels,
		styleTiers,
	)

	return stage
}

// 5. Complex 3: Automotive ISO 26262 ASIL-D Autonomous Emergency Braking (AEB) Safety Specification
func buildIso26262AebSafetySpec() *models.Stage {
	stage := models.NewStage("iso26262_aeb_safety_spec")
	ts := "2026-12-09T11:00:00Z"

	lib := (&models.Library{
		Name:                         "ISO 26262 ASIL-D Autonomous Emergency Braking (AEB) Safety Spec",
		Description:                  "Automotive ISO 26262 Functional & Technical Safety Specification for a 77 GHz Radar + Stereo Camera Autonomous Emergency Braking system.",
		Identifier:                   "_reqif_hdr_iso26262_aeb",
		Title:                        "ISO 26262 ASIL-D Autonomous Emergency Braking (AEB) Safety Specification",
		Comment:                      "Decomposes HARA Safety Goals (ISO 26262-3) into Functional Safety Concept (FSR) and Radar/Camera Fusion & ESC Brake Actuation Technical Safety Requirements (TSR).",
		CreationTime:                 ts,
		RepositoryID:                 "repo-auto-aeb-asild",
		ReqIFToolID:                  "Gong ReqIF DSM",
		ReqIFVersion:                 "1.0",
		SourceToolID:                 "Gong ReqIF DSM",
		IsRootLibrary:                true,
		IsSpecificationsNodeExpanded: true,
		IsSpecObjectsNodeExpanded:    true,
		IsSpecRelationsNodeExpanded:  true,
		IsDiagramsNodeExpanded:       true,
	}).Stage(stage)
	lib.IsExpanded = true

	s := initReqStdSchema(stage, lib, ts)

	dtAsil, evAsil := newReqEnumDatatype(stage, lib, "T_ISO26262_ASIL", "_dt_asil", ts, []struct{ name, color string }{
		{"ASIL-D", "Crimson"},
		{"ASIL-C", "Navy"},
		{"ASIL-B", "Sea_Green"},
	})
	dtVerif, evVerif := newReqEnumDatatype(stage, lib, "T_ISO26262_Verification", "_dt_iso_verif", ts, []struct{ name, color string }{
		{"Fault-Injection HIL Rig", "Crimson"},
		{"EuroNCAP Proving Ground", "Navy"},
		{"FMEDA & Cut-Set FTA", "Sea_Green"},
		{"Back-to-Back Lockstep SIL", "Amber"},
	})

	adAsil := newReqTableAttr(stage, "ASIL", "_ad_asil", dtAsil, 3, ts)
	adFtti := newReqTableAttr(stage, "FTTI_ms", "_ad_ftti_ms", s.dtInt, 4, ts)
	adVerif := newReqTableAttr(stage, "VerificationMethod", "_ad_iso_verif", dtVerif, 5, ts)

	sotSG := (&models.SpecObjectType{
		Name:           "ISO 26262 Safety Goal",
		Identifier:     "_sot_iso_sg",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adAsil, adFtti, adVerif},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	sotFSR := (&models.SpecObjectType{
		Name:           "Functional Safety Req",
		Identifier:     "_sot_iso_fsr",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adAsil, adFtti, adVerif},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	sotTSR := (&models.SpecObjectType{
		Name:           "Technical Safety Req",
		Identifier:     "_sot_iso_tsr",
		SpecAttributes: []*models.AttributeDefinition{s.adPUID, s.adText, adAsil, adFtti, adVerif},
		IsNodeExpanded: true,
		ShowRelations:  true,
		LastChange:     ts,
	}).Stage(stage)
	lib.SpecObjectTypes = append(lib.SpecObjectTypes, sotSG, sotFSR, sotTSR)

	sec1 := addHeadingObj(stage, lib, s, "SEC-1", "Hazard Analysis & Safety Goals (ISO 26262-3)",
		"Top-level vehicle HARA Safety Goals preventing false-positive highway phantom braking and ensuring collision mitigation and driver override.")
	sec2 := addHeadingObj(stage, lib, s, "SEC-2", "Functional Safety Concept (ISO 26262-3 Cl. 8)",
		"Dual-modality perception plausibility, staged FCW-to-AEB intervention, driver override cancellation, and degraded safe state transition.")
	sec3 := addHeadingObj(stage, lib, s, "SEC-3", "Technical Safety Requirements — Fusion & Actuation (ISO 26262-4)",
		"gPTP sensor sync, ASIL-D lockstep safety voter, AUTOSAR E2E Profile 5 bus protection, ESC pressure dynamics, and SPFM/LFM hardware metrics.")

	mkTier := func(sot *models.SpecObjectType, puid, text, asil string, ftti int, verif string) *models.SpecObject {
		return addReqObj(stage, lib, sot, puid, text,
			addEnumVal(stage, puid, adAsil, evAsil[asil]),
			addIntVal(stage, puid, adFtti, ftti),
			addEnumVal(stage, puid, adVerif, evVerif[verif]),
		)
	}

	sg1 := mkTier(sotSG, "AEB-SG-001", "The vehicle shall prevent unintended autonomous deceleration exceeding 2.0 m/s2 on unobstructed highway lanes (S3, E4, C3 -> ASIL-D).", "ASIL-D", 100, "EuroNCAP Proving Ground")
	sg2 := mkTier(sotSG, "AEB-SG-002", "The vehicle shall autonomously apply emergency braking up to 9.5 m/s2 when collision Time-To-Collision (TTC) with a forward vehicle or VRU falls below critical braking threshold.", "ASIL-C", 150, "EuroNCAP Proving Ground")
	sg3 := mkTier(sotSG, "AEB-SG-003", "The vehicle shall abort autonomous braking torque within 100 ms whenever intentional driver evasive steering or accelerator kick-down override is detected.", "ASIL-D", 100, "Fault-Injection HIL Rig")

	fsr1 := mkTier(sotFSR, "AEB-FSR-101", "Full autonomous braking (> 4.0 m/s2) shall require independent target corroboration from both the 77 GHz Front Corner/Long-Range Radar and Forward Stereo Camera.", "ASIL-D", 80, "Back-to-Back Lockstep SIL")
	fsr2 := mkTier(sotFSR, "AEB-FSR-102", "The ADAS Controller shall issue Forward Collision Warning (FCW) acoustic/haptic alert at TTC <= 2.4 s before engaging partial/full AEB at TTC <= 1.1 s.", "ASIL-B", 150, "EuroNCAP Proving Ground")
	fsr3 := mkTier(sotFSR, "AEB-FSR-103", "The Override Arbitrator shall inhibit or release AEB deceleration whenever accelerator pedal position > 85% or steering wheel torque > 3.5 Nm.", "ASIL-D", 60, "Fault-Injection HIL Rig")
	fsr4 := mkTier(sotFSR, "AEB-FSR-104", "Upon radar blockage, camera blindness, or fusion fault, the system shall transition to Safe State (AEB Inhibited + Cluster Amber Warning) within FTTI.", "ASIL-C", 500, "Fault-Injection HIL Rig")

	tsr1 := mkTier(sotTSR, "AEB-TSR-201", "77 GHz FMCW radar range-Doppler detections and stereo camera bounding tracks shall be time-aligned within +/- 5 ms using IEEE 802.1AS gPTP.", "ASIL-D", 40, "Fault-Injection HIL Rig")
	tsr2 := mkTier(sotTSR, "AEB-TSR-202", "An independent ASIL-D lockstep safety voter core shall verify range, closing speed, and lateral path overlap independently of the QM neural-network perception pipeline.", "ASIL-D", 40, "Back-to-Back Lockstep SIL")
	tsr3 := mkTier(sotTSR, "AEB-TSR-203", "ADAS-to-ESC deceleration command frames over Automotive Ethernet / CAN-FD shall be protected by AUTOSAR E2E Profile 5 (CRC-16, sequence counter, 20 ms timeout).", "ASIL-D", 20, "Fault-Injection HIL Rig")
	tsr4 := mkTier(sotTSR, "AEB-TSR-204", "The ESC hydraulic modulator shall achieve 9.5 m/s2 peak deceleration within 180 ms on dry asphalt while preserving closed-loop ABS wheel-slip control.", "ASIL-C", 150, "EuroNCAP Proving Ground")
	tsr5 := mkTier(sotTSR, "AEB-TSR-205", "Dual-channel Hall-effect pedal travel and torsion-bar torque sensors shall cross-check plausibility every 5 ms and inhibit AEB within 40 ms on sensor mismatch.", "ASIL-D", 40, "Fault-Injection HIL Rig")
	tsr6 := mkTier(sotTSR, "AEB-TSR-206", "Continuous radome attenuation and CMOS contrast self-diagnostics shall detect snow/mud occlusion and assert degraded safe inhibit within 1,500 ms.", "ASIL-B", 1500, "EuroNCAP Proving Ground")
	tsr7 := mkTier(sotTSR, "AEB-TSR-207", "The Safety MCU architecture (dual-core lockstep + PMIC watchdog) shall achieve Single-Point Fault Metric (SPFM) >= 99.0% and Latent-Fault Metric (LFM) >= 90.0%.", "ASIL-D", 50, "FMEDA & Cut-Set FTA")

	rels := []*models.SpecRelation{
		addSpecRel(stage, lib, "REL-AEB-01", s.srtSatisfies, fsr1, sg1),
		addSpecRel(stage, lib, "REL-AEB-02", s.srtSatisfies, fsr1, sg2),
		addSpecRel(stage, lib, "REL-AEB-03", s.srtSatisfies, fsr2, sg2),
		addSpecRel(stage, lib, "REL-AEB-04", s.srtSatisfies, fsr3, sg3),
		addSpecRel(stage, lib, "REL-AEB-05", s.srtSatisfies, fsr4, sg1),
		addSpecRel(stage, lib, "REL-AEB-06", s.srtDerives, tsr1, fsr1),
		addSpecRel(stage, lib, "REL-AEB-07", s.srtDerives, tsr2, fsr1),
		addSpecRel(stage, lib, "REL-AEB-08", s.srtDerives, tsr3, fsr1),
		addSpecRel(stage, lib, "REL-AEB-09", s.srtDerives, tsr3, fsr3),
		addSpecRel(stage, lib, "REL-AEB-10", s.srtDerives, tsr4, fsr2),
		addSpecRel(stage, lib, "REL-AEB-11", s.srtDerives, tsr5, fsr3),
		addSpecRel(stage, lib, "REL-AEB-12", s.srtDerives, tsr6, fsr4),
		addSpecRel(stage, lib, "REL-AEB-13", s.srtDerives, tsr7, tsr2),
	}

	spec := (&models.Specification{
		Name:        "SPEC-ISO26262-AEB-001",
		Identifier:  "_spec_iso26262_aeb",
		Description: "ISO 26262 ASIL-D Autonomous Emergency Braking Functional & Technical Safety Specification",
		Type:        s.sptSRS,
		Children: []*models.SpecHierarchy{
			addHierNode(stage, sec1, addHierNode(stage, sg1), addHierNode(stage, sg2), addHierNode(stage, sg3)),
			addHierNode(stage, sec2, addHierNode(stage, fsr1), addHierNode(stage, fsr2), addHierNode(stage, fsr3), addHierNode(stage, fsr4)),
			addHierNode(stage, sec3,
				addHierNode(stage, tsr1),
				addHierNode(stage, tsr2, addHierNode(stage, tsr7)),
				addHierNode(stage, tsr3),
				addHierNode(stage, tsr4),
				addHierNode(stage, tsr5),
				addHierNode(stage, tsr6),
			),
		},
		IsChildrenNodeExpanded: true,
		IsNodeExpanded:         true,
		IsSelected:             true,
		IsWithHeadingNumbering: true,
		LastChange:             ts,
	}).Stage(stage)
	lib.Specifications = append(lib.Specifications, spec)

	styleIso := func(so *models.SpecObject, sh *models.SpecObjectShape) {
		switch so.Type {
		case sotSG:
			sh.SetIsPresentationOverridden(true)
			sh.SetColor("#fef2f2")
			sh.SetFillOpacity(1.0)
			sh.SetStroke("#dc2626")
			sh.SetStrokeWidth(1.8)
			sh.SetStrokeOpacity(1.0)
			sh.SetRX(8)
		case sotTSR:
			sh.SetIsPresentationOverridden(true)
			sh.SetColor("#ecfdf5")
			sh.SetFillOpacity(1.0)
			sh.SetStroke("#059669")
			sh.SetStrokeWidth(1.8)
			sh.SetStrokeOpacity(1.0)
			sh.SetRX(8)
		}
	}

	diag1 := (&models.DiagramReq{
		Name:                      "1. ISO 26262 Safety Goal -> FSR -> TSR V-Model Traceability",
		Description:               "End-to-end ASIL-D decomposition from HARA Safety Goals through Functional Safety Concept to Technical Safety Requirements.",
		IsChecked:                 true,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	diag2 := (&models.DiagramReq{
		Name:                      "2. Complete AEB Safety Specification Chapter Structure",
		Description:               "Full chapter and requirement breakdown of the ISO 26262 AEB Safety Specification.",
		IsChecked:                 false,
		IsEditable_:               true,
		IsShowPrefix:              true,
		IsInAutoLayoutMode:        true,
		DefaultBoxWidth:           310,
		DefaultBoxHeigth:          120,
		IsSpecObjectsNodeExpanded: true,
	}).Stage(stage)
	lib.Diagrams = append(lib.Diagrams, diag1, diag2)

	populateDiagramShapes(stage, diag1,
		[]*models.SpecObject{sg1, sg2, sg3, fsr1, fsr2, fsr3, fsr4, tsr1, tsr2, tsr3, tsr4, tsr5, tsr6, tsr7},
		rels,
		styleIso,
	)
	populateDiagramShapes(stage, diag2,
		[]*models.SpecObject{sec1, sg1, sg2, sg3, sec2, fsr1, fsr2, fsr3, fsr4, sec3, tsr1, tsr2, tsr3, tsr4, tsr5, tsr6, tsr7},
		rels,
		styleIso,
	)

	return stage
}

func TestGenerateExamples(t *testing.T) {
	if os.Getenv("GENERATE_EXAMPLES") != "1" {
		t.Skip("set GENERATE_EXAMPLES=1 to regenerate req examples")
	}

	// NOTE: data/stage.go is intentionally kept 100% untouched because dsm/req/trace tests depend on it.
	dataDir := "data"
	settleAndWriteReqStage(t, buildSimpleAuthServiceSRS(), filepath.Join(dataDir, "simple_auth_service_srs.go"))
	settleAndWriteReqStage(t, buildSimplePitotProbeSpec(), filepath.Join(dataDir, "simple_pitot_probe_spec.go"))
	settleAndWriteReqStage(t, buildEurocaeEd153Surveillance(), filepath.Join(dataDir, "eurocae_ed153_surveillance.go"))
	settleAndWriteReqStage(t, buildDo178cFlightControlSRS(), filepath.Join(dataDir, "do178c_flight_control_srs.go"))
	settleAndWriteReqStage(t, buildIso26262AebSafetySpec(), filepath.Join(dataDir, "iso26262_aeb_safety_spec.go"))
}

func TestExamplesLoadAndMenu(t *testing.T) {
	expectedExamples := []string{
		"do178c_flight_control_srs.go",
		"eurocae_ed153_surveillance.go",
		"iso26262_aeb_safety_spec.go",
		"simple_auth_service_srs.go",
		"simple_pitot_probe_spec.go",
	}

	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatalf("failed reading data dir: %v", err)
	}

	var gotExamples []string
	hasStageGo := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if e.Name() == "stage.go" {
			hasStageGo = true
			continue
		}
		gotExamples = append(gotExamples, e.Name())
	}
	slices.Sort(gotExamples)

	if !hasStageGo {
		t.Errorf("expected data/stage.go to remain intact")
	}
	if !slices.Equal(gotExamples, expectedExamples) {
		t.Fatalf("unexpected examples in data/: got %v, want %v", gotExamples, expectedExamples)
	}

	allFiles := append(slices.Clone(expectedExamples), "stage.go")
	for _, name := range allFiles {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("data", name)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed reading %s: %v", path, err)
			}

			stage := models.NewStage(name)
			if err := models.ParseAstFromBytes(stage, raw); err != nil {
				t.Fatalf("ParseAstFromBytes(%s) failed: %v", name, err)
			}
			stage.ComputeReverseMaps()
			stage.ComputeInstancesNb()
			stage.ComputeReferenceAndOrders()

			models.DataFS = &dataFS
			stager := models.NewStager(http.NewServeMux(), stage, nil)

			rootLib := stager.GetRootLibrary()
			if rootLib == nil || strings.TrimSpace(rootLib.Name) == "" {
				t.Errorf("%s: expected non-empty root library", name)
			}
			if len(rootLib.Specifications) == 0 {
				t.Errorf("%s: expected at least one ReqIF Specification", name)
			}
			if len(rootLib.SpecObjects) < 4 {
				t.Errorf("%s: expected SpecObjects, got %d", name, len(rootLib.SpecObjects))
			}

			checked := 0
			for _, d := range stage.GetInstancesSorted[*models.DiagramReq]() {
				if d.IsChecked {
					checked++
				}
			}
			if checked == 0 {
				t.Errorf("%s: expected a checked DiagramReq", name)
			}
			if stager.GetSvgObject() == nil {
				t.Errorf("%s: expected active SVG diagram", name)
			}

			// Verify OMG ReqIF 1.2 XML + renderingConf export succeeds cleanly.
			xmlBytes, confBytes, err := models.MarshalReqIFWithRenderingConf(stage)
			if err != nil {
				t.Fatalf("%s: MarshalReqIFWithRenderingConf failed: %v", name, err)
			}
			if len(xmlBytes) == 0 || len(confBytes) == 0 {
				t.Errorf("%s: expected non-empty ReqIF XML and renderingConf", name)
			}
		})
	}

	// Verify Examples menu lists all 5 examples and hides stage.go.
	models.DataFS = &dataFS
	menuStage := models.NewStage("reqMenuCheck")
	stager := models.NewStager(http.NewServeMux(), menuStage, nil)
	treeStage := stager.GetTreeStage()

	var examplesNode *tree.Node
	for _, tr := range treeStage.GetInstances() {
		if treeObj, ok := tr.(*tree.Tree); ok {
			for _, rn := range treeObj.RootNodes {
				if rn.Name == "Examples" {
					examplesNode = rn
				}
			}
		}
	}
	if examplesNode == nil || examplesNode.Menu == nil {
		t.Fatalf("expected Examples node with Menu in Req Tree")
	}

	var buttonNames []string
	for _, btn := range examplesNode.Menu.Buttons {
		if btn.Name == "stage.go" {
			t.Errorf("stage.go must be hidden from Examples menu")
		}
		buttonNames = append(buttonNames, btn.Name)
	}
	slices.Sort(buttonNames)
	if !slices.Equal(buttonNames, expectedExamples) {
		t.Fatalf("Examples menu buttons mismatch: got %v, want %v", buttonNames, expectedExamples)
	}
}

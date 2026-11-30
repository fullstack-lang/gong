package models

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"html"
	"log"
	"strings"
	"time"

	reqif_xsd "github.com/fullstack-lang/gong/app/reqif/go/models"
	button "github.com/fullstack-lang/gong/lib/button/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
)

const (
	reqifNamespace = "http://www.omg.org/spec/ReqIF/20110401/reqif.xsd"
	xhtmlNamespace = "http://www.w3.org/1999/xhtml"

	builtinXHTMLDatatypeID     = "_dt_reqif_xhtml_builtin"
	builtinStringDatatypeID    = "_dt_reqif_string_builtin"
	builtinDefaultSpecObjType  = "_sot_reqif_default"
	builtinDefaultSpecType     = "_spt_reqif_default"
	builtinDefaultSpecRelType  = "_srt_reqif_default"
	builtinAttrPUIDID          = "_ad_reqif_foreign_id"
	builtinAttrChapterNameID   = "_ad_reqif_chapter_name"
	builtinAttrTextID          = "_ad_reqif_text"
)

func (stager *Stager) reqifExportButton() {
	if stager.exportButtonStage == nil {
		return
	}
	stager.exportButtonStage.Reset()

	layout := &button.Layout{}
	group := &button.Group{
		Percentage: 100,
		NbColumns:  1,
	}
	layout.Groups = append(layout.Groups, group)

	exportBtn := &button.Button{
		Name:                "ExportReqIF",
		Label:               "Export to ReqIF (.reqif)",
		Icon:                string(buttons.BUTTON_fact_check),
		HasToolTip:          true,
		ToolTipText:         "Populate OMG ReqIF 1.2 XSD model (app/reqif/go/models) and download .reqif XML",
		ToolTipPosition:     button.Above,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceFilled,
		Color:               button.MatButtonPaletteTypePrimary,
		OnClick: func() {
			stager.ExportReqIF()
		},
	}
	group.Buttons = append(group.Buttons, exportBtn)

	stager.exportButtonStage.StageBranch(layout)
	stager.exportButtonStage.Commit()
}

// ExportReqIF builds the XSD-compliant app/reqif/go/models.REQ_IF graph, marshals it to XML,
// and triggers a browser file download via stager.loadStage.
func (stager *Stager) ExportReqIF() {
	xmlBytes, err := MarshalReqIFXML(stager.stage)
	if err != nil {
		log.Println("ExportReqIF error:", err)
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), "ReqIF export failed: "+err.Error())
		}
		return
	}

	outName := "export.reqif"
	for _, lib := range stager.stage.GetInstancesByOrder[*Library]() {
		if lib.IsRootLibrary && strings.TrimSpace(lib.Name) != "" {
			safe := strings.ReplaceAll(strings.TrimSpace(lib.Name), "/", "_")
			outName = safe + ".reqif"
			break
		}
	}

	fileToDownload := &load.FileToDownload{
		Name:                 "PROMPT_SAVE_FILE_DIALOG_" + outName,
		Base64EncodedContent: base64.StdEncoding.EncodeToString(xmlBytes),
	}

	stager.loadStage.Reset()
	stager.loadStage.StageBranch(fileToDownload)
	stageLoadInputs(stager)
	stager.loadStage.Commit()

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Exported %s (%d bytes)", outName, len(xmlBytes)))
	}
}

// BuildReqIFModel populates a vanilla XSD-generated *reqif_xsd.REQ_IF structure from stage.
func BuildReqIFModel(stage *Stage) *reqif_xsd.REQ_IF {
	var rootLib *Library
	for _, lib := range stage.GetInstancesByOrder[*Library]() {
		if lib.IsRootLibrary {
			rootLib = lib
			break
		}
	}
	if rootLib == nil {
		libs := stage.GetInstancesByOrder[*Library]()
		if len(libs) > 0 {
			rootLib = libs[0]
		}
	}

	headerID := "_reqif_header_0001"
	title := "ReqIF Exchange Document"
	comment := ""
	creationTime := "2026-01-01T00:00:00Z"
	repoID := ""
	toolID := "Gong ReqIF DSM"
	version := "1.0"
	sourceToolID := "Gong ReqIF DSM"

	if rootLib != nil {
		if rootLib.Identifier != "" {
			headerID = rootLib.Identifier
		}
		if rootLib.Title != "" {
			title = rootLib.Title
		} else if rootLib.Name != "" {
			title = rootLib.Name
		}
		comment = rootLib.Comment
		if rootLib.CreationTime != "" {
			creationTime = rootLib.CreationTime
		}
		repoID = rootLib.RepositoryID
		if rootLib.ReqIFToolID != "" {
			toolID = rootLib.ReqIFToolID
		}
		if rootLib.ReqIFVersion != "" {
			version = rootLib.ReqIFVersion
		}
		if rootLib.SourceToolID != "" {
			sourceToolID = rootLib.SourceToolID
		}
	}

	aDatatypes := &reqif_xsd.A_DATATYPES{}
	aSpecTypes := &reqif_xsd.A_SPEC_TYPES{}
	aSpecObjects := &reqif_xsd.A_SPEC_OBJECTS{}
	aSpecRelations := &reqif_xsd.A_SPEC_RELATIONS{}
	aSpecifications := &reqif_xsd.A_SPECIFICATIONS{}

	hasXHTMLDT := false
	hasStringDT := false
	var firstXHTMLDTID string
	var firstStringDTID string

	for i, dt := range stage.GetInstancesByOrder[*DatatypeDefinition]() {
		id := nonEmptyID(dt.Identifier, "dt", dt.Name, i)
		lc := nonEmptyTime(dt.LastChange, creationTime)
		switch dt.Kind {
		case DATATYPE_XHTML:
			hasXHTMLDT = true
			if firstXHTMLDTID == "" {
				firstXHTMLDTID = id
			}
			aDatatypes.DATATYPE_DEFINITION_XHTML = append(aDatatypes.DATATYPE_DEFINITION_XHTML, &reqif_xsd.DATATYPE_DEFINITION_XHTML{
				IDENTIFIER:  id,
				LONG_NAME:   dt.Name,
				DESC:        dt.Description,
				LAST_CHANGE: lc,
			})
		case DATATYPE_INTEGER:
			aDatatypes.DATATYPE_DEFINITION_INTEGER = append(aDatatypes.DATATYPE_DEFINITION_INTEGER, &reqif_xsd.DATATYPE_DEFINITION_INTEGER{
				IDENTIFIER:  id,
				LONG_NAME:   dt.Name,
				DESC:        dt.Description,
				LAST_CHANGE: lc,
				MIN:         dt.Min,
				MAX:         dt.Max,
			})
		case DATATYPE_REAL:
			aDatatypes.DATATYPE_DEFINITION_REAL = append(aDatatypes.DATATYPE_DEFINITION_REAL, &reqif_xsd.DATATYPE_DEFINITION_REAL{
				IDENTIFIER:  id,
				LONG_NAME:   dt.Name,
				DESC:        dt.Description,
				LAST_CHANGE: lc,
				ACCURACY:    dt.Accuracy,
				MIN:         float64(dt.Min),
				MAX:         float64(dt.Max),
			})
		case DATATYPE_BOOLEAN:
			aDatatypes.DATATYPE_DEFINITION_BOOLEAN = append(aDatatypes.DATATYPE_DEFINITION_BOOLEAN, &reqif_xsd.DATATYPE_DEFINITION_BOOLEAN{
				IDENTIFIER:  id,
				LONG_NAME:   dt.Name,
				DESC:        dt.Description,
				LAST_CHANGE: lc,
			})
		case DATATYPE_DATE:
			aDatatypes.DATATYPE_DEFINITION_DATE = append(aDatatypes.DATATYPE_DEFINITION_DATE, &reqif_xsd.DATATYPE_DEFINITION_DATE{
				IDENTIFIER:  id,
				LONG_NAME:   dt.Name,
				DESC:        dt.Description,
				LAST_CHANGE: lc,
			})
		case DATATYPE_ENUMERATION:
			specVals := &reqif_xsd.A_SPECIFIED_VALUES{}
			for j, ev := range dt.SpecifiedValues {
				if ev == nil {
					continue
				}
				evID := nonEmptyID(ev.Identifier, "enum", ev.Name, j)
				specVals.ENUM_VALUE = append(specVals.ENUM_VALUE, &reqif_xsd.ENUM_VALUE{
					IDENTIFIER:  evID,
					LONG_NAME:   ev.Name,
					DESC:        ev.Description,
					LAST_CHANGE: nonEmptyTime(ev.LastChange, creationTime),
					PROPERTIES: &reqif_xsd.A_PROPERTIES{
						EMBEDDED_VALUE: &reqif_xsd.EMBEDDED_VALUE{
							KEY:           ev.Key,
							OTHER_CONTENT: ev.OtherContent,
						},
					},
				})
			}
			aDatatypes.DATATYPE_DEFINITION_ENUMERATION = append(aDatatypes.DATATYPE_DEFINITION_ENUMERATION, &reqif_xsd.DATATYPE_DEFINITION_ENUMERATION{
				IDENTIFIER:       id,
				LONG_NAME:        dt.Name,
				DESC:             dt.Description,
				LAST_CHANGE:      lc,
				SPECIFIED_VALUES: specVals,
			})
		default:
			hasStringDT = true
			if firstStringDTID == "" {
				firstStringDTID = id
			}
			maxLen := dt.MaxLength
			if maxLen <= 0 {
				maxLen = 4096
			}
			aDatatypes.DATATYPE_DEFINITION_STRING = append(aDatatypes.DATATYPE_DEFINITION_STRING, &reqif_xsd.DATATYPE_DEFINITION_STRING{
				IDENTIFIER:  id,
				LONG_NAME:   dt.Name,
				DESC:        dt.Description,
				LAST_CHANGE: lc,
				MAX_LENGTH:  maxLen,
			})
		}
	}

	if !hasXHTMLDT {
		firstXHTMLDTID = builtinXHTMLDatatypeID
		aDatatypes.DATATYPE_DEFINITION_XHTML = append(aDatatypes.DATATYPE_DEFINITION_XHTML, &reqif_xsd.DATATYPE_DEFINITION_XHTML{
			IDENTIFIER:  builtinXHTMLDatatypeID,
			LONG_NAME:   "XHTML",
			LAST_CHANGE: creationTime,
		})
	}
	if !hasStringDT {
		firstStringDTID = builtinStringDatatypeID
		aDatatypes.DATATYPE_DEFINITION_STRING = append(aDatatypes.DATATYPE_DEFINITION_STRING, &reqif_xsd.DATATYPE_DEFINITION_STRING{
			IDENTIFIER:  builtinStringDatatypeID,
			LONG_NAME:   "String",
			LAST_CHANGE: creationTime,
			MAX_LENGTH:  4096,
		})
	}

	// Track per-SpecObjectType standard attribute IDs (PUID, ChapterName, Text) so convenience fields serialize cleanly
	type stdAttrIDs struct {
		puidID    string
		chapterID string
		textID    string
		puidXHTML bool
		chapXHTML bool
	}
	sotStdAttrs := make(map[*SpecObjectType]*stdAttrIDs)

	convertAttrDefs := func(defs []*AttributeDefinition, ensureConvenience bool) (*reqif_xsd.A_SPEC_ATTRIBUTES, *stdAttrIDs) {
		out := &reqif_xsd.A_SPEC_ATTRIBUTES{}
		std := &stdAttrIDs{}
		for idx, ad := range defs {
			if ad == nil {
				continue
			}
			adID := nonEmptyID(ad.Identifier, "attr", ad.Name, idx)
			lc := nonEmptyTime(ad.LastChange, creationTime)
			kind := DATATYPE_STRING
			dtID := firstStringDTID
			if ad.Datatype != nil {
				if ad.Datatype.Kind != "" {
					kind = ad.Datatype.Kind
				}
				dtID = nonEmptyID(ad.Datatype.Identifier, "dt", ad.Datatype.Name, idx)
			}

			switch ad.Name {
			case "ReqIF.ForeignID", "IE PUID", "PUID":
				std.puidID = adID
				std.puidXHTML = (kind == DATATYPE_XHTML)
			case "ReqIF.ChapterName", "ChapterName":
				std.chapterID = adID
				std.chapXHTML = (kind == DATATYPE_XHTML)
			case "ReqIF.Text", "Text":
				std.textID = adID
			}

			switch kind {
			case DATATYPE_XHTML:
				out.ATTRIBUTE_DEFINITION_XHTML = append(out.ATTRIBUTE_DEFINITION_XHTML, &reqif_xsd.ATTRIBUTE_DEFINITION_XHTML{
					IDENTIFIER:  adID,
					LONG_NAME:   ad.Name,
					DESC:        ad.Description,
					LAST_CHANGE: lc,
					IS_EDITABLE: ad.IsEditable,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_XHTML_REF{DATATYPE_DEFINITION_XHTML_REF: dtID},
				})
			case DATATYPE_INTEGER:
				out.ATTRIBUTE_DEFINITION_INTEGER = append(out.ATTRIBUTE_DEFINITION_INTEGER, &reqif_xsd.ATTRIBUTE_DEFINITION_INTEGER{
					IDENTIFIER:  adID,
					LONG_NAME:   ad.Name,
					DESC:        ad.Description,
					LAST_CHANGE: lc,
					IS_EDITABLE: ad.IsEditable,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_INTEGER_REF{DATATYPE_DEFINITION_INTEGER_REF: dtID},
				})
			case DATATYPE_REAL:
				out.ATTRIBUTE_DEFINITION_REAL = append(out.ATTRIBUTE_DEFINITION_REAL, &reqif_xsd.ATTRIBUTE_DEFINITION_REAL{
					IDENTIFIER:  adID,
					LONG_NAME:   ad.Name,
					DESC:        ad.Description,
					LAST_CHANGE: lc,
					IS_EDITABLE: ad.IsEditable,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_REAL_REF{DATATYPE_DEFINITION_REAL_REF: dtID},
				})
			case DATATYPE_BOOLEAN:
				out.ATTRIBUTE_DEFINITION_BOOLEAN = append(out.ATTRIBUTE_DEFINITION_BOOLEAN, &reqif_xsd.ATTRIBUTE_DEFINITION_BOOLEAN{
					IDENTIFIER:  adID,
					LONG_NAME:   ad.Name,
					DESC:        ad.Description,
					LAST_CHANGE: lc,
					IS_EDITABLE: ad.IsEditable,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_BOOLEAN_REF{DATATYPE_DEFINITION_BOOLEAN_REF: dtID},
				})
			case DATATYPE_DATE:
				out.ATTRIBUTE_DEFINITION_DATE = append(out.ATTRIBUTE_DEFINITION_DATE, &reqif_xsd.ATTRIBUTE_DEFINITION_DATE{
					IDENTIFIER:  adID,
					LONG_NAME:   ad.Name,
					DESC:        ad.Description,
					LAST_CHANGE: lc,
					IS_EDITABLE: ad.IsEditable,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_DATE_REF{DATATYPE_DEFINITION_DATE_REF: dtID},
				})
			case DATATYPE_ENUMERATION:
				out.ATTRIBUTE_DEFINITION_ENUMERATION = append(out.ATTRIBUTE_DEFINITION_ENUMERATION, &reqif_xsd.ATTRIBUTE_DEFINITION_ENUMERATION{
					IDENTIFIER:   adID,
					LONG_NAME:    ad.Name,
					DESC:         ad.Description,
					LAST_CHANGE:  lc,
					IS_EDITABLE:  ad.IsEditable,
					MULTI_VALUED: ad.MultiValued,
					TYPE:         &reqif_xsd.A_DATATYPE_DEFINITION_ENUMERATION_REF{DATATYPE_DEFINITION_ENUMERATION_REF: dtID},
				})
			default:
				out.ATTRIBUTE_DEFINITION_STRING = append(out.ATTRIBUTE_DEFINITION_STRING, &reqif_xsd.ATTRIBUTE_DEFINITION_STRING{
					IDENTIFIER:  adID,
					LONG_NAME:   ad.Name,
					DESC:        ad.Description,
					LAST_CHANGE: lc,
					IS_EDITABLE: ad.IsEditable,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_STRING_REF{DATATYPE_DEFINITION_STRING_REF: dtID},
				})
			}
		}

		if ensureConvenience {
			if std.puidID == "" {
				std.puidID = builtinAttrPUIDID
				out.ATTRIBUTE_DEFINITION_STRING = append(out.ATTRIBUTE_DEFINITION_STRING, &reqif_xsd.ATTRIBUTE_DEFINITION_STRING{
					IDENTIFIER:  builtinAttrPUIDID,
					LONG_NAME:   "ReqIF.ForeignID",
					LAST_CHANGE: creationTime,
					IS_EDITABLE: true,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_STRING_REF{DATATYPE_DEFINITION_STRING_REF: firstStringDTID},
				})
			}
			if std.chapterID == "" {
				std.chapterID = builtinAttrChapterNameID
				std.chapXHTML = true
				out.ATTRIBUTE_DEFINITION_XHTML = append(out.ATTRIBUTE_DEFINITION_XHTML, &reqif_xsd.ATTRIBUTE_DEFINITION_XHTML{
					IDENTIFIER:  builtinAttrChapterNameID,
					LONG_NAME:   "ReqIF.ChapterName",
					LAST_CHANGE: creationTime,
					IS_EDITABLE: true,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_XHTML_REF{DATATYPE_DEFINITION_XHTML_REF: firstXHTMLDTID},
				})
			}
			if std.textID == "" {
				std.textID = builtinAttrTextID
				out.ATTRIBUTE_DEFINITION_XHTML = append(out.ATTRIBUTE_DEFINITION_XHTML, &reqif_xsd.ATTRIBUTE_DEFINITION_XHTML{
					IDENTIFIER:  builtinAttrTextID,
					LONG_NAME:   "ReqIF.Text",
					LAST_CHANGE: creationTime,
					IS_EDITABLE: true,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_XHTML_REF{DATATYPE_DEFINITION_XHTML_REF: firstXHTMLDTID},
				})
			}
		}
		return out, std
	}

	sotList := stage.GetInstancesByOrder[*SpecObjectType]()
	for i, sot := range sotList {
		id := nonEmptyID(sot.Identifier, "sot", sot.Name, i)
		attrs, std := convertAttrDefs(sot.SpecAttributes, true)
		// Namespace built-in IDs per SpecObjectType when multiple SpecObjectTypes exist
		if len(sotList) > 1 {
			for _, a := range attrs.ATTRIBUTE_DEFINITION_STRING {
				if a.IDENTIFIER == builtinAttrPUIDID {
					a.IDENTIFIER = id + "_foreign_id"
					std.puidID = a.IDENTIFIER
				}
			}
			for _, a := range attrs.ATTRIBUTE_DEFINITION_XHTML {
				if a.IDENTIFIER == builtinAttrChapterNameID {
					a.IDENTIFIER = id + "_chapter_name"
					std.chapterID = a.IDENTIFIER
				}
				if a.IDENTIFIER == builtinAttrTextID {
					a.IDENTIFIER = id + "_text"
					std.textID = a.IDENTIFIER
				}
			}
		}
		sotStdAttrs[sot] = std
		aSpecTypes.SPEC_OBJECT_TYPE = append(aSpecTypes.SPEC_OBJECT_TYPE, &reqif_xsd.SPEC_OBJECT_TYPE{
			IDENTIFIER:      id,
			LONG_NAME:       sot.Name,
			DESC:            sot.Description,
			LAST_CHANGE:     nonEmptyTime(sot.LastChange, creationTime),
			SPEC_ATTRIBUTES: attrs,
		})
	}

	var fallbackStd *stdAttrIDs
	if len(sotList) == 0 && len(stage.GetInstancesByOrder[*SpecObject]()) > 0 {
		attrs, std := convertAttrDefs(nil, true)
		fallbackStd = std
		aSpecTypes.SPEC_OBJECT_TYPE = append(aSpecTypes.SPEC_OBJECT_TYPE, &reqif_xsd.SPEC_OBJECT_TYPE{
			IDENTIFIER:      builtinDefaultSpecObjType,
			LONG_NAME:       "Requirement Type",
			LAST_CHANGE:     creationTime,
			SPEC_ATTRIBUTES: attrs,
		})
	}

	sptList := stage.GetInstancesByOrder[*SpecificationType]()
	for i, spt := range sptList {
		id := nonEmptyID(spt.Identifier, "spt", spt.Name, i)
		attrs, _ := convertAttrDefs(spt.SpecAttributes, false)
		aSpecTypes.SPECIFICATION_TYPE = append(aSpecTypes.SPECIFICATION_TYPE, &reqif_xsd.SPECIFICATION_TYPE{
			IDENTIFIER:      id,
			LONG_NAME:       spt.Name,
			DESC:            spt.Description,
			LAST_CHANGE:     nonEmptyTime(spt.LastChange, creationTime),
			SPEC_ATTRIBUTES: attrs,
		})
	}
	if len(sptList) == 0 && len(stage.GetInstancesByOrder[*Specification]()) > 0 {
		aSpecTypes.SPECIFICATION_TYPE = append(aSpecTypes.SPECIFICATION_TYPE, &reqif_xsd.SPECIFICATION_TYPE{
			IDENTIFIER:  builtinDefaultSpecType,
			LONG_NAME:   "Specification Type",
			LAST_CHANGE: creationTime,
		})
	}

	srtList := stage.GetInstancesByOrder[*SpecRelationType]()
	for i, srt := range srtList {
		id := nonEmptyID(srt.Identifier, "srt", srt.Name, i)
		attrs, _ := convertAttrDefs(srt.SpecAttributes, false)
		aSpecTypes.SPEC_RELATION_TYPE = append(aSpecTypes.SPEC_RELATION_TYPE, &reqif_xsd.SPEC_RELATION_TYPE{
			IDENTIFIER:      id,
			LONG_NAME:       srt.Name,
			DESC:            srt.Description,
			LAST_CHANGE:     nonEmptyTime(srt.LastChange, creationTime),
			SPEC_ATTRIBUTES: attrs,
		})
	}
	if len(srtList) == 0 && len(stage.GetInstancesByOrder[*SpecRelation]()) > 0 {
		aSpecTypes.SPEC_RELATION_TYPE = append(aSpecTypes.SPEC_RELATION_TYPE, &reqif_xsd.SPEC_RELATION_TYPE{
			IDENTIFIER:  builtinDefaultSpecRelType,
			LONG_NAME:   "Traceability Relation Type",
			LAST_CHANGE: creationTime,
		})
	}

	convertValues := func(vals []*AttributeValue) (*reqif_xsd.A_ATTRIBUTE_VALUE_XHTML_1, map[string]bool) {
		vOut := &reqif_xsd.A_ATTRIBUTE_VALUE_XHTML_1{}
		coveredDefIDs := make(map[string]bool)
		for idx, av := range vals {
			if av == nil || av.Definition == nil {
				continue
			}
			defID := nonEmptyID(av.Definition.Identifier, "attr", av.Definition.Name, idx)
			coveredDefIDs[defID] = true
			kind := DATATYPE_STRING
			if av.Definition.Datatype != nil && av.Definition.Datatype.Kind != "" {
				kind = av.Definition.Datatype.Kind
			}
			switch kind {
			case DATATYPE_XHTML:
				raw := av.XHTMLValue
				if raw == "" {
					raw = av.StringValue
				}
				vOut.ATTRIBUTE_VALUE_XHTML = append(vOut.ATTRIBUTE_VALUE_XHTML, &reqif_xsd.ATTRIBUTE_VALUE_XHTML{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_XHTML_REF{ATTRIBUTE_DEFINITION_XHTML_REF: defID},
					THE_VALUE:  &reqif_xsd.XHTML_CONTENT{EnclosedText: wrapXHTMLDiv(raw)},
				})
			case DATATYPE_INTEGER:
				vOut.ATTRIBUTE_VALUE_INTEGER = append(vOut.ATTRIBUTE_VALUE_INTEGER, &reqif_xsd.ATTRIBUTE_VALUE_INTEGER{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_INTEGER_REF{ATTRIBUTE_DEFINITION_INTEGER_REF: defID},
					THE_VALUE:  av.IntValue,
				})
			case DATATYPE_REAL:
				vOut.ATTRIBUTE_VALUE_REAL = append(vOut.ATTRIBUTE_VALUE_REAL, &reqif_xsd.ATTRIBUTE_VALUE_REAL{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_REAL_REF{ATTRIBUTE_DEFINITION_REAL_REF: defID},
					THE_VALUE:  av.RealValue,
				})
			case DATATYPE_BOOLEAN:
				vOut.ATTRIBUTE_VALUE_BOOLEAN = append(vOut.ATTRIBUTE_VALUE_BOOLEAN, &reqif_xsd.ATTRIBUTE_VALUE_BOOLEAN{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_BOOLEAN_REF{ATTRIBUTE_DEFINITION_BOOLEAN_REF: defID},
					THE_VALUE:  av.BoolValue,
				})
			case DATATYPE_DATE:
				vOut.ATTRIBUTE_VALUE_DATE = append(vOut.ATTRIBUTE_VALUE_DATE, &reqif_xsd.ATTRIBUTE_VALUE_DATE{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_DATE_REF{ATTRIBUTE_DEFINITION_DATE_REF: defID},
					THE_VALUE:  av.DateValue,
				})
			case DATATYPE_ENUMERATION:
				for j, ev := range av.EnumValues {
					if ev == nil {
						continue
					}
					evID := nonEmptyID(ev.Identifier, "enum", ev.Name, j)
					vOut.ATTRIBUTE_VALUE_ENUMERATION = append(vOut.ATTRIBUTE_VALUE_ENUMERATION, &reqif_xsd.ATTRIBUTE_VALUE_ENUMERATION{
						DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_ENUMERATION_REF{ATTRIBUTE_DEFINITION_ENUMERATION_REF: defID},
						VALUES:     &reqif_xsd.A_ENUM_VALUE_REF{ENUM_VALUE_REF: evID},
					})
				}
			default:
				vOut.ATTRIBUTE_VALUE_STRING = append(vOut.ATTRIBUTE_VALUE_STRING, &reqif_xsd.ATTRIBUTE_VALUE_STRING{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_STRING_REF{ATTRIBUTE_DEFINITION_STRING_REF: defID},
					THE_VALUE:  av.StringValue,
				})
			}
		}
		return vOut, coveredDefIDs
	}

	soIDMap := make(map[*SpecObject]string)
	for i, so := range stage.GetInstancesByOrder[*SpecObject]() {
		id := nonEmptyID(so.Identifier, "so", so.Name, i)
		soIDMap[so] = id

		typeRef := builtinDefaultSpecObjType
		std := fallbackStd
		if so.Type != nil {
			typeRef = nonEmptyID(so.Type.Identifier, "sot", so.Type.Name, 0)
			std = sotStdAttrs[so.Type]
		} else if len(sotList) > 0 {
			typeRef = nonEmptyID(sotList[0].Identifier, "sot", sotList[0].Name, 0)
			std = sotStdAttrs[sotList[0]]
		}

		vals, covered := convertValues(so.Values)
		if std != nil {
			if so.PUID != "" && !covered[std.puidID] {
				if std.puidXHTML {
					vals.ATTRIBUTE_VALUE_XHTML = append(vals.ATTRIBUTE_VALUE_XHTML, &reqif_xsd.ATTRIBUTE_VALUE_XHTML{
						DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_XHTML_REF{ATTRIBUTE_DEFINITION_XHTML_REF: std.puidID},
						THE_VALUE:  &reqif_xsd.XHTML_CONTENT{EnclosedText: wrapXHTMLDiv(so.PUID)},
					})
				} else {
					vals.ATTRIBUTE_VALUE_STRING = append(vals.ATTRIBUTE_VALUE_STRING, &reqif_xsd.ATTRIBUTE_VALUE_STRING{
						DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_STRING_REF{ATTRIBUTE_DEFINITION_STRING_REF: std.puidID},
						THE_VALUE:  so.PUID,
					})
				}
			}
			if so.ChapterName != "" && !covered[std.chapterID] {
				if std.chapXHTML {
					vals.ATTRIBUTE_VALUE_XHTML = append(vals.ATTRIBUTE_VALUE_XHTML, &reqif_xsd.ATTRIBUTE_VALUE_XHTML{
						DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_XHTML_REF{ATTRIBUTE_DEFINITION_XHTML_REF: std.chapterID},
						THE_VALUE:  &reqif_xsd.XHTML_CONTENT{EnclosedText: wrapXHTMLDiv(so.ChapterName)},
					})
				} else {
					vals.ATTRIBUTE_VALUE_STRING = append(vals.ATTRIBUTE_VALUE_STRING, &reqif_xsd.ATTRIBUTE_VALUE_STRING{
						DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_STRING_REF{ATTRIBUTE_DEFINITION_STRING_REF: std.chapterID},
						THE_VALUE:  so.ChapterName,
					})
				}
			}
			if so.Text != "" && !covered[std.textID] {
				vals.ATTRIBUTE_VALUE_XHTML = append(vals.ATTRIBUTE_VALUE_XHTML, &reqif_xsd.ATTRIBUTE_VALUE_XHTML{
					DEFINITION: &reqif_xsd.A_ATTRIBUTE_DEFINITION_XHTML_REF{ATTRIBUTE_DEFINITION_XHTML_REF: std.textID},
					THE_VALUE:  &reqif_xsd.XHTML_CONTENT{EnclosedText: wrapXHTMLDiv(so.Text)},
				})
			}
		}

		aSpecObjects.SPEC_OBJECT = append(aSpecObjects.SPEC_OBJECT, &reqif_xsd.SPEC_OBJECT{
			IDENTIFIER:  id,
			LONG_NAME:   so.Name,
			DESC:        so.Description,
			LAST_CHANGE: nonEmptyTime(so.LastChange, creationTime),
			VALUES:      vals,
			TYPE:        &reqif_xsd.A_SPEC_OBJECT_TYPE_REF{SPEC_OBJECT_TYPE_REF: typeRef},
		})
	}

	for i, sr := range stage.GetInstancesByOrder[*SpecRelation]() {
		if sr.Source == nil || sr.Target == nil {
			continue
		}
		id := nonEmptyID(sr.Identifier, "sr", sr.Name, i)
		typeRef := builtinDefaultSpecRelType
		if sr.Type != nil {
			typeRef = nonEmptyID(sr.Type.Identifier, "srt", sr.Type.Name, 0)
		} else if len(srtList) > 0 {
			typeRef = nonEmptyID(srtList[0].Identifier, "srt", srtList[0].Name, 0)
		}
		vals, _ := convertValues(sr.Values)
		aSpecRelations.SPEC_RELATION = append(aSpecRelations.SPEC_RELATION, &reqif_xsd.SPEC_RELATION{
			IDENTIFIER:  id,
			LONG_NAME:   sr.Name,
			DESC:        sr.Description,
			LAST_CHANGE: nonEmptyTime(sr.LastChange, creationTime),
			VALUES:      vals,
			SOURCE:      &reqif_xsd.A_SOURCE_1{SPEC_OBJECT_REF: soIDMap[sr.Source]},
			TARGET:      &reqif_xsd.A_SOURCE_1{SPEC_OBJECT_REF: soIDMap[sr.Target]},
			TYPE:        &reqif_xsd.A_SPEC_RELATION_TYPE_REF{SPEC_RELATION_TYPE_REF: typeRef},
		})
	}

	var buildHierarchy func(nodes []*SpecHierarchy, visited map[*SpecHierarchy]bool) *reqif_xsd.A_CHILDREN
	buildHierarchy = func(nodes []*SpecHierarchy, visited map[*SpecHierarchy]bool) *reqif_xsd.A_CHILDREN {
		if len(nodes) == 0 {
			return nil
		}
		out := &reqif_xsd.A_CHILDREN{}
		for idx, sh := range nodes {
			if sh == nil || visited[sh] {
				continue
			}
			visited[sh] = true
			shID := nonEmptyID(sh.Identifier, "sh", sh.Name, idx)
			xsdSH := &reqif_xsd.SPEC_HIERARCHY{
				IDENTIFIER:        shID,
				LONG_NAME:         sh.Name,
				DESC:              sh.Description,
				LAST_CHANGE:       nonEmptyTime(sh.LastChange, creationTime),
				IS_EDITABLE:       sh.IsEditable,
				IS_TABLE_INTERNAL: sh.IsTableInternal,
			}
			if sh.Object != nil {
				xsdSH.OBJECT = &reqif_xsd.A_OBJECT{SPEC_OBJECT_REF: soIDMap[sh.Object]}
			}
			xsdSH.CHILDREN = buildHierarchy(sh.Children, visited)
			out.SPEC_HIERARCHY = append(out.SPEC_HIERARCHY, xsdSH)
		}
		return out
	}

	for i, sp := range stage.GetInstancesByOrder[*Specification]() {
		id := nonEmptyID(sp.Identifier, "spec", sp.Name, i)
		typeRef := builtinDefaultSpecType
		if sp.Type != nil {
			typeRef = nonEmptyID(sp.Type.Identifier, "spt", sp.Type.Name, 0)
		} else if len(sptList) > 0 {
			typeRef = nonEmptyID(sptList[0].Identifier, "spt", sptList[0].Name, 0)
		}
		vals, _ := convertValues(sp.Values)
		visited := make(map[*SpecHierarchy]bool)
		aSpecifications.SPECIFICATION = append(aSpecifications.SPECIFICATION, &reqif_xsd.SPECIFICATION{
			IDENTIFIER:  id,
			LONG_NAME:   sp.Name,
			DESC:        sp.Description,
			LAST_CHANGE: nonEmptyTime(sp.LastChange, creationTime),
			TYPE:        &reqif_xsd.A_SPECIFICATION_TYPE_REF{SPECIFICATION_TYPE_REF: typeRef},
			CHILDREN:    buildHierarchy(sp.Children, visited),
			VALUES:      vals,
		})
	}

	return &reqif_xsd.REQ_IF{
		THE_HEADER: &reqif_xsd.A_THE_HEADER{
			REQ_IF_HEADER: &reqif_xsd.REQ_IF_HEADER{
				IDENTIFIER:      headerID,
				COMMENT:         comment,
				CREATION_TIME:   creationTime,
				REPOSITORY_ID:   repoID,
				REQ_IF_TOOL_ID:  toolID,
				REQ_IF_VERSION:  version,
				SOURCE_TOOL_ID:  sourceToolID,
				TITLE:           title,
			},
		},
		CORE_CONTENT: &reqif_xsd.A_CORE_CONTENT{
			REQ_IF_CONTENT: &reqif_xsd.REQ_IF_CONTENT{
				DATATYPES:      aDatatypes,
				SPEC_TYPES:     aSpecTypes,
				SPEC_OBJECTS:   aSpecObjects,
				SPEC_RELATIONS: aSpecRelations,
				SPECIFICATIONS: aSpecifications,
			},
		},
	}
}

// MarshalReqIFXML serializes stage into an indented OMG ReqIF 1.2 XML document using app/reqif/go/models.
func MarshalReqIFXML(stage *Stage) ([]byte, error) {
	reqifModel := BuildReqIFModel(stage)

	var buf bytes.Buffer
	buf.WriteString(xml.Header)

	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	start := xml.StartElement{
		Name: xml.Name{Local: "REQ-IF"},
		Attr: []xml.Attr{
			{Name: xml.Name{Local: "xmlns"}, Value: reqifNamespace},
			{Name: xml.Name{Local: "xmlns:xhtml"}, Value: xhtmlNamespace},
		},
	}
	if err := enc.EncodeElement(reqifModel, start); err != nil {
		return nil, err
	}
	if err := enc.Flush(); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

func wrapXHTMLDiv(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "<xhtml:") {
		return trimmed
	}
	return "<xhtml:div>" + html.EscapeString(trimmed) + "</xhtml:div>"
}

func nonEmptyID(id, prefix, name string, idx int) string {
	if strings.TrimSpace(id) != "" {
		return strings.TrimSpace(id)
	}
	return sanitizeReqIFID(prefix, name, idx)
}

func nonEmptyTime(t, fallback string) string {
	if strings.TrimSpace(t) != "" {
		return strings.TrimSpace(t)
	}
	return fallback
}

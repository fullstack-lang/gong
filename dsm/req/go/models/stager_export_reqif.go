package models

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"html"
	"log"
	"path"
	"path/filepath"
	"strings"
	"time"

	reqif_xsd "github.com/fullstack-lang/gong/app/reqif/go/models"
	button "github.com/fullstack-lang/gong/lib/button/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
)

const (
	reqifNamespace          = "http://www.omg.org/spec/ReqIF/20110401/reqif.xsd"
	xhtmlNamespace          = "http://www.w3.org/1999/xhtml"
	reqifModelsImportPath   = "github.com/fullstack-lang/gong/app/reqif/go/models"

	builtinXHTMLDatatypeID    = "_dt_reqif_xhtml_builtin"
	builtinStringDatatypeID   = "_dt_reqif_string_builtin"
	builtinDefaultSpecObjType = "_sot_reqif_default"
	builtinDefaultSpecType    = "_spt_reqif_default"
	builtinDefaultSpecRelType = "_srt_reqif_default"
	builtinAttrPUIDID         = "_ad_reqif_foreign_id"
	builtinAttrChapterNameID  = "_ad_reqif_chapter_name"
	builtinAttrTextID         = "_ad_reqif_text"
)

// ReqIFZAttachment represents a supplemental file (such as an SVG, PNG, or JPG diagram)
// bundled alongside the root .reqif XML document inside an OMG ReqIF 1.2 .reqifz archive.
type ReqIFZAttachment struct {
	Path    string
	Content []byte
}

func (stager *Stager) reqifExportButton() {
	if stager.exportButtonStage == nil {
		return
	}
	stager.exportButtonStage.Reset()

	layout := &button.Layout{}
	group := &button.Group{
		Percentage: 100,
		NbColumns:  3,
	}
	layout.Groups = append(layout.Groups, group)

	exportBtn := &button.Button{
		Name:                "ExportReqIF",
		Label:               "ReqIF",
		Icon:                string(buttons.BUTTON_fact_check),
		HasToolTip:          true,
		ToolTipText:         "Download OMG ReqIF 1.2 (.reqif) and app/reqif rendering configuration (-renderingConf.go)",
		ToolTipPosition:     button.Above,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceFilled,
		Color:               button.MatButtonPaletteTypePrimary,
		OnClick: func() {
			stager.ExportReqIF()
		},
	}

	exportReqIFZBtn := &button.Button{
		Name:                "ExportReqIFZ",
		Label:               "ReqIFZ",
		Icon:                string(buttons.BUTTON_folder_zip),
		HasToolTip:          true,
		ToolTipText:         "Download OMG ReqIF 1.2 archive (.reqifz) and app/reqif rendering configuration (-renderingConf.go)",
		ToolTipPosition:     button.Above,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceFilled,
		Color:               button.MatButtonPaletteTypePrimary,
		OnClick: func() {
			stager.ExportReqIFZ()
		},
	}

	renderingConfBtn := &button.Button{
		Name:                "ExportReqIFRenderingConf",
		Label:               "Render Conf",
		Icon:                string(buttons.BUTTON_tune),
		HasToolTip:          true,
		ToolTipText:         "Export app/reqif rendering configuration Go stage file (-renderingConf.go)",
		ToolTipPosition:     button.Above,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceOutlined,
		Color:               button.MatButtonPaletteTypePrimary,
		OnClick: func() {
			stager.ExportReqIFRenderingConf()
		},
	}

	group.Buttons = append(group.Buttons, exportBtn, exportReqIFZBtn, renderingConfBtn)

	stager.exportButtonStage.StageBranch(layout)
	stager.exportButtonStage.Commit()
}

// ExportBaseName derives the base file name (without extension) for exported ReqIF artifacts.
func ExportBaseName(stage *Stage) string {
	for _, lib := range stage.GetInstancesByOrder[*Library]() {
		if lib.IsRootLibrary && strings.TrimSpace(lib.Name) != "" {
			return strings.ReplaceAll(strings.TrimSpace(lib.Name), "/", "_")
		}
	}
	for _, lib := range stage.GetInstancesByOrder[*Library]() {
		if strings.TrimSpace(lib.Name) != "" {
			return strings.ReplaceAll(strings.TrimSpace(lib.Name), "/", "_")
		}
	}
	return "export"
}

// ReqIFRenderingConfPath derives the companion -renderingConf.go path for a .reqif / .reqifz file path.
func ReqIFRenderingConfPath(reqifPath string) string {
	ext := filepath.Ext(reqifPath)
	base := strings.TrimSuffix(reqifPath, ext)
	if base == "" {
		base = "export"
	}
	return base + "-renderingConf.go"
}

func (stager *Stager) activeExportLoadStage() *load.Stage {
	if stager.externalLoadStage != nil {
		return stager.externalLoadStage
	}
	return stager.loadStage
}

// ExportReqIF builds both the XSD-compliant .reqif XML and the companion -renderingConf.go
// Go stage file for app/reqif, and triggers browser downloads for both files via loadStage.
func (stager *Stager) ExportReqIF() {
	xmlBytes, confBytes, err := MarshalReqIFWithRenderingConf(stager.stage)
	if err != nil {
		log.Println("ExportReqIF error:", err)
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), "ReqIF export failed: "+err.Error())
		}
		return
	}

	baseName := ExportBaseName(stager.stage)
	stager.downloadReqIFBundle(baseName+".reqif", xmlBytes, baseName+"-renderingConf.go", confBytes)
}

// ExportReqIFZ builds an OMG ReqIF 1.2 .reqifz ZIP archive (ready to bundle diagram attachments)
// together with the companion -renderingConf.go Go stage file for app/reqif, and triggers browser
// downloads for both files via loadStage.
func (stager *Stager) ExportReqIFZ(attachments ...ReqIFZAttachment) {
	reqifzBytes, confBytes, err := MarshalReqIFZWithRenderingConf(stager.stage, attachments...)
	if err != nil {
		log.Println("ExportReqIFZ error:", err)
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), "ReqIFZ export failed: "+err.Error())
		}
		return
	}

	baseName := ExportBaseName(stager.stage)
	stager.downloadReqIFBundle(baseName+".reqifz", reqifzBytes, baseName+"-renderingConf.go", confBytes)
}

func (stager *Stager) downloadReqIFBundle(outName string, payloadBytes []byte, confOutName string, confBytes []byte) {
	if ls := stager.activeExportLoadStage(); ls != nil {
		withInputs := (ls == stager.loadStage)
		// 1. Trigger immediate download of <name>.reqif or <name>.reqifz
		primaryDownload := &load.FileToDownload{
			Name:                 outName,
			Base64EncodedContent: base64.StdEncoding.EncodeToString(payloadBytes),
		}
		ls.Reset()
		ls.StageBranch(primaryDownload)
		if withInputs {
			stageLoadInputs(stager)
		}
		ls.Commit()

		time.Sleep(250 * time.Millisecond)

		// 2. Trigger immediate download of <name>-renderingConf.go
		confDownload := &load.FileToDownload{
			Name:                 confOutName,
			Base64EncodedContent: base64.StdEncoding.EncodeToString(confBytes),
		}
		ls.Reset()
		ls.StageBranch(confDownload)
		if withInputs {
			stageLoadInputs(stager)
		}
		ls.Commit()

		time.Sleep(250 * time.Millisecond)

		// 3. Reset loadStage back to clean upload state so page refreshes do not re-download
		ls.Reset()
		if withInputs {
			stageLoadInputs(stager)
		}
		ls.Commit()
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(
			time.Now(),
			fmt.Sprintf("Exported %s (%d bytes) and %s (%d bytes)", outName, len(payloadBytes), confOutName, len(confBytes)),
		)
	}
}

// ExportReqIFRenderingConf exports only the companion -renderingConf.go Go stage file for app/reqif.
func (stager *Stager) ExportReqIFRenderingConf() {
	confBytes, err := MarshalReqIFRenderingConf(stager.stage)
	if err != nil {
		log.Println("ExportReqIFRenderingConf error:", err)
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), "Rendering conf export failed: "+err.Error())
		}
		return
	}

	confOutName := ExportBaseName(stager.stage) + "-renderingConf.go"

	if ls := stager.activeExportLoadStage(); ls != nil {
		fileToDownload := &load.FileToDownload{
			Name:                 "PROMPT_SAVE_FILE_DIALOG_" + confOutName,
			Base64EncodedContent: base64.StdEncoding.EncodeToString(confBytes),
		}
		ls.Reset()
		ls.StageBranch(fileToDownload)
		if ls == stager.loadStage {
			stageLoadInputs(stager)
		}
		ls.Commit()
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(
			time.Now(),
			fmt.Sprintf("Exported %s (%d bytes)", confOutName, len(confBytes)),
		)
	}
}

// BuildReqIFModel populates a vanilla XSD-generated *reqif_xsd.REQ_IF structure from stage.
func BuildReqIFModel(stage *Stage) *reqif_xsd.REQ_IF {
	reqifModel, _ := BuildReqIFBundle(stage)
	return reqifModel
}

// BuildReqIFRenderingStage builds an app/reqif *reqif_xsd.Stage populated with all
// SPECIFICATION_Rendering, SPEC_OBJECT_TYPE_Rendering, and ATTRIBUTE_DEFINITION_*_Rendering
// instances matching the identifiers emitted by BuildReqIFModel(stage).
func BuildReqIFRenderingStage(stage *Stage) *reqif_xsd.Stage {
	_, renderingStage := BuildReqIFBundle(stage)
	return renderingStage
}

// BuildReqIFBundle populates both the XSD *reqif_xsd.REQ_IF model and the companion
// *reqif_xsd.Stage containing the rendering configuration for app/reqif.
func BuildReqIFBundle(stage *Stage) (*reqif_xsd.REQ_IF, *reqif_xsd.Stage) {
	renderingStage := reqif_xsd.NewStage("renderingConf")
	useSmartDefaults := !hasAnyRenderingConfigured(stage)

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

	// Track per-SpecObjectType standard attribute IDs (PUID, ChapterName, Text) and per-owner
	// AttributeDefinition ID overrides so shared AttributeDefinitions serialize with globally unique xs:IDs.
	type stdAttrIDs struct {
		puidID    string
		chapterID string
		textID    string
		puidXHTML bool
		chapXHTML bool
	}
	sotStdAttrs := make(map[*SpecObjectType]*stdAttrIDs)
	sotAttrIDMap := make(map[*SpecObjectType]map[*AttributeDefinition]string)
	sptAttrIDMap := make(map[*SpecificationType]map[*AttributeDefinition]string)
	srtAttrIDMap := make(map[*SpecRelationType]map[*AttributeDefinition]string)
	usedAttrDefIDs := make(map[string]bool)

	stageAttrRendering := func(kind DatatypeKind, adID string, showInTable, showInTitle, showInSubject bool, rank int) {
		base := reqif_xsd.ATTRIBUTE_DEFINITION_Rendering{
			Name:          adID,
			ShowInTable:   showInTable,
			ShowInTitle:   showInTitle,
			ShowInSubject: showInSubject,
			Rank:          rank,
		}
		switch kind {
		case DATATYPE_XHTML:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_XHTML_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		case DATATYPE_INTEGER:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_INTEGER_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		case DATATYPE_REAL:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_REAL_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		case DATATYPE_BOOLEAN:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_BOOLEAN_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		case DATATYPE_DATE:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_DATE_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		case DATATYPE_ENUMERATION:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_ENUMERATION_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		default:
			(&reqif_xsd.ATTRIBUTE_DEFINITION_STRING_Rendering{ATTRIBUTE_DEFINITION_Rendering: base}).Stage(renderingStage)
		}
	}

	allocUniqueAttrID := func(candidate, ownerPrefix string, idx int) string {
		if !usedAttrDefIDs[candidate] {
			usedAttrDefIDs[candidate] = true
			return candidate
		}
		prefixed := ownerPrefix + "_" + candidate
		if !usedAttrDefIDs[prefixed] {
			usedAttrDefIDs[prefixed] = true
			return prefixed
		}
		numbered := fmt.Sprintf("%s_%d", prefixed, idx)
		usedAttrDefIDs[numbered] = true
		return numbered
	}

	sotList := stage.GetInstancesByOrder[*SpecObjectType]()

	convertAttrDefs := func(
		ownerID string,
		defs []*AttributeDefinition,
		ensureConvenience bool,
		ownerIsHeading bool,
		onSpecObjectType bool,
	) (*reqif_xsd.A_SPEC_ATTRIBUTES, *stdAttrIDs, map[*AttributeDefinition]string) {
		out := &reqif_xsd.A_SPEC_ATTRIBUTES{}
		std := &stdAttrIDs{}
		idMap := make(map[*AttributeDefinition]string)

		for idx, ad := range defs {
			if ad == nil {
				continue
			}
			rawID := nonEmptyID(ad.Identifier, "attr", ad.Name, idx)
			adID := allocUniqueAttrID(rawID, ownerID, idx)
			idMap[ad] = adID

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

			showInTable, showInTitle, showInSubject, rank := effectiveAttrRendering(ad, onSpecObjectType, ownerIsHeading, idx+1, useSmartDefaults)
			stageAttrRendering(kind, adID, showInTable, showInTitle, showInSubject, rank)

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
				cand := builtinAttrPUIDID
				if len(sotList) > 1 {
					cand = ownerID + "_foreign_id"
				}
				std.puidID = allocUniqueAttrID(cand, ownerID, len(defs)+1)
				stageAttrRendering(DATATYPE_STRING, std.puidID, false, !ownerIsHeading, false, 1)
				out.ATTRIBUTE_DEFINITION_STRING = append(out.ATTRIBUTE_DEFINITION_STRING, &reqif_xsd.ATTRIBUTE_DEFINITION_STRING{
					IDENTIFIER:  std.puidID,
					LONG_NAME:   "ReqIF.ForeignID",
					LAST_CHANGE: creationTime,
					IS_EDITABLE: true,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_STRING_REF{DATATYPE_DEFINITION_STRING_REF: firstStringDTID},
				})
			}
			if std.chapterID == "" {
				cand := builtinAttrChapterNameID
				if len(sotList) > 1 {
					cand = ownerID + "_chapter_name"
				}
				std.chapterID = allocUniqueAttrID(cand, ownerID, len(defs)+2)
				std.chapXHTML = true
				stageAttrRendering(DATATYPE_XHTML, std.chapterID, false, ownerIsHeading, false, 1)
				out.ATTRIBUTE_DEFINITION_XHTML = append(out.ATTRIBUTE_DEFINITION_XHTML, &reqif_xsd.ATTRIBUTE_DEFINITION_XHTML{
					IDENTIFIER:  std.chapterID,
					LONG_NAME:   "ReqIF.ChapterName",
					LAST_CHANGE: creationTime,
					IS_EDITABLE: true,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_XHTML_REF{DATATYPE_DEFINITION_XHTML_REF: firstXHTMLDTID},
				})
			}
			if std.textID == "" {
				cand := builtinAttrTextID
				if len(sotList) > 1 {
					cand = ownerID + "_text"
				}
				std.textID = allocUniqueAttrID(cand, ownerID, len(defs)+3)
				stageAttrRendering(DATATYPE_XHTML, std.textID, false, false, true, 2)
				out.ATTRIBUTE_DEFINITION_XHTML = append(out.ATTRIBUTE_DEFINITION_XHTML, &reqif_xsd.ATTRIBUTE_DEFINITION_XHTML{
					IDENTIFIER:  std.textID,
					LONG_NAME:   "ReqIF.Text",
					LAST_CHANGE: creationTime,
					IS_EDITABLE: true,
					TYPE:        &reqif_xsd.A_DATATYPE_DEFINITION_XHTML_REF{DATATYPE_DEFINITION_XHTML_REF: firstXHTMLDTID},
				})
			}
		}
		return out, std, idMap
	}

	for i, sot := range sotList {
		id := nonEmptyID(sot.Identifier, "sot", sot.Name, i)
		isNodeExpanded, showIdentifier, showName, showRelations, isHeading := effectiveSpecObjectTypeRendering(sot, useSmartDefaults)

		attrs, std, idMap := convertAttrDefs(id, sot.SpecAttributes, true, isHeading, true)
		sotStdAttrs[sot] = std
		sotAttrIDMap[sot] = idMap

		(&reqif_xsd.SPEC_OBJECT_TYPE_Rendering{
			Name:           id,
			IsNodeExpanded: isNodeExpanded,
			ShowIdentifier: showIdentifier,
			ShowName:       showName,
			ShowRelations:  showRelations,
			IsHeading:      isHeading,
		}).Stage(renderingStage)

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
		attrs, std, _ := convertAttrDefs(builtinDefaultSpecObjType, nil, true, false, true)
		fallbackStd = std
		(&reqif_xsd.SPEC_OBJECT_TYPE_Rendering{
			Name:           builtinDefaultSpecObjType,
			IsNodeExpanded: true,
			ShowRelations:  true,
		}).Stage(renderingStage)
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
		attrs, _, idMap := convertAttrDefs(id, spt.SpecAttributes, false, false, false)
		sptAttrIDMap[spt] = idMap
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
		attrs, _, idMap := convertAttrDefs(id, srt.SpecAttributes, false, false, false)
		srtAttrIDMap[srt] = idMap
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

	convertValues := func(vals []*AttributeValue, idMap map[*AttributeDefinition]string) (*reqif_xsd.A_ATTRIBUTE_VALUE_XHTML_1, map[string]bool) {
		vOut := &reqif_xsd.A_ATTRIBUTE_VALUE_XHTML_1{}
		coveredDefIDs := make(map[string]bool)
		for idx, av := range vals {
			if av == nil || av.Definition == nil {
				continue
			}
			defID := ""
			if idMap != nil {
				defID = idMap[av.Definition]
			}
			if defID == "" {
				defID = nonEmptyID(av.Definition.Identifier, "attr", av.Definition.Name, idx)
			}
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
		var idMap map[*AttributeDefinition]string
		if so.Type != nil {
			typeRef = nonEmptyID(so.Type.Identifier, "sot", so.Type.Name, 0)
			std = sotStdAttrs[so.Type]
			idMap = sotAttrIDMap[so.Type]
		} else if len(sotList) > 0 {
			typeRef = nonEmptyID(sotList[0].Identifier, "sot", sotList[0].Name, 0)
			std = sotStdAttrs[sotList[0]]
			idMap = sotAttrIDMap[sotList[0]]
		}

		vals, covered := convertValues(so.Values, idMap)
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
		var idMap map[*AttributeDefinition]string
		if sr.Type != nil {
			typeRef = nonEmptyID(sr.Type.Identifier, "srt", sr.Type.Name, 0)
			idMap = srtAttrIDMap[sr.Type]
		} else if len(srtList) > 0 {
			typeRef = nonEmptyID(srtList[0].Identifier, "srt", srtList[0].Name, 0)
			idMap = srtAttrIDMap[srtList[0]]
		}
		vals, _ := convertValues(sr.Values, idMap)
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

	specList := stage.GetInstancesByOrder[*Specification]()
	anySpecSelected := false
	for _, sp := range specList {
		if sp.IsSelected {
			anySpecSelected = true
			break
		}
	}

	selectedAssigned := false
	for i, sp := range specList {
		id := nonEmptyID(sp.Identifier, "spec", sp.Name, i)
		typeRef := builtinDefaultSpecType
		var idMap map[*AttributeDefinition]string
		if sp.Type != nil {
			typeRef = nonEmptyID(sp.Type.Identifier, "spt", sp.Type.Name, 0)
			idMap = sptAttrIDMap[sp.Type]
		} else if len(sptList) > 0 {
			typeRef = nonEmptyID(sptList[0].Identifier, "spt", sptList[0].Name, 0)
			idMap = sptAttrIDMap[sptList[0]]
		}
		vals, _ := convertValues(sp.Values, idMap)

		isNodeExpanded := sp.IsNodeExpanded
		isSelected := sp.IsSelected
		isWithHeadingNumbering := sp.IsWithHeadingNumbering
		if useSmartDefaults {
			isNodeExpanded = true
			isSelected = sp.IsSelected || (i == 0)
			isWithHeadingNumbering = true
		} else if !anySpecSelected {
			isSelected = (i == 0)
		}
		if isSelected {
			if !selectedAssigned {
				selectedAssigned = true
			} else {
				isSelected = false
			}
		}

		(&reqif_xsd.SPECIFICATION_Rendering{
			Name:                   id,
			IsNodeExpanded:         isNodeExpanded,
			IsSelected:             isSelected,
			IsWithHeadingNumbering: isWithHeadingNumbering,
		}).Stage(renderingStage)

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

	reqifDoc := &reqif_xsd.REQ_IF{
		THE_HEADER: &reqif_xsd.A_THE_HEADER{
			REQ_IF_HEADER: &reqif_xsd.REQ_IF_HEADER{
				IDENTIFIER:     headerID,
				COMMENT:        comment,
				CREATION_TIME:  creationTime,
				REPOSITORY_ID:  repoID,
				REQ_IF_TOOL_ID: toolID,
				REQ_IF_VERSION: version,
				SOURCE_TOOL_ID: sourceToolID,
				TITLE:          title,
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

	return reqifDoc, renderingStage
}

// MarshalReqIFXML serializes stage into an indented OMG ReqIF 1.2 XML document using app/reqif/go/models.
func MarshalReqIFXML(stage *Stage) ([]byte, error) {
	reqifModel := BuildReqIFModel(stage)
	return marshalReqIFElement(reqifModel)
}

// MarshalReqIFRenderingConf serializes the stage's app/reqif rendering configuration into a stage.go-like Go file.
func MarshalReqIFRenderingConf(stage *Stage) ([]byte, error) {
	renderingStage := BuildReqIFRenderingStage(stage)
	contentStr, err := renderingStage.MarshallToString(reqifModelsImportPath, "main")
	if err != nil {
		return nil, err
	}
	return []byte(contentStr), nil
}

// MarshalReqIFWithRenderingConf builds both the OMG ReqIF 1.2 XML document and its companion
// app/reqif rendering configuration Go stage file from a single consistent pass.
func MarshalReqIFWithRenderingConf(stage *Stage) ([]byte, []byte, error) {
	reqifModel, renderingStage := BuildReqIFBundle(stage)
	xmlBytes, err := marshalReqIFElement(reqifModel)
	if err != nil {
		return nil, nil, err
	}
	confStr, err := renderingStage.MarshallToString(reqifModelsImportPath, "main")
	if err != nil {
		return nil, nil, err
	}
	return xmlBytes, []byte(confStr), nil
}

// PackReqIFZArchive packages an OMG ReqIF 1.2 XML payload at the root of a .reqifz ZIP archive
// together with any optional supplemental attachments (e.g. SVG/PNG/JPG diagrams).
func PackReqIFZArchive(reqifEntryName string, xmlBytes []byte, attachments ...ReqIFZAttachment) ([]byte, error) {
	entryName := strings.TrimSpace(filepath.Base(filepath.ToSlash(reqifEntryName)))
	if entryName == "" || entryName == "." || entryName == "/" {
		entryName = "export.reqif"
	} else if !strings.EqualFold(path.Ext(entryName), ".reqif") {
		entryName = strings.TrimSuffix(entryName, path.Ext(entryName)) + ".reqif"
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	seen := map[string]bool{entryName: true}
	now := time.Now().UTC()

	w, err := zw.CreateHeader(&zip.FileHeader{
		Name:     entryName,
		Method:   zip.Deflate,
		Modified: now,
	})
	if err != nil {
		_ = zw.Close()
		return nil, fmt.Errorf("creating %s in reqifz archive: %w", entryName, err)
	}
	if _, err := w.Write(xmlBytes); err != nil {
		_ = zw.Close()
		return nil, fmt.Errorf("writing %s in reqifz archive: %w", entryName, err)
	}

	for _, att := range attachments {
		cleanPath := path.Clean(strings.TrimLeft(filepath.ToSlash(strings.TrimSpace(att.Path)), "/"))
		if cleanPath == "" || cleanPath == "." || strings.HasPrefix(cleanPath, "../") || cleanPath == ".." {
			continue
		}
		if seen[cleanPath] {
			continue
		}
		seen[cleanPath] = true

		aw, err := zw.CreateHeader(&zip.FileHeader{
			Name:     cleanPath,
			Method:   zip.Deflate,
			Modified: now,
		})
		if err != nil {
			_ = zw.Close()
			return nil, fmt.Errorf("creating attachment %s in reqifz archive: %w", cleanPath, err)
		}
		if _, err := aw.Write(att.Content); err != nil {
			_ = zw.Close()
			return nil, fmt.Errorf("writing attachment %s in reqifz archive: %w", cleanPath, err)
		}
	}

	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("closing reqifz archive: %w", err)
	}
	return buf.Bytes(), nil
}

// MarshalReqIFZ serializes stage into an OMG ReqIF 1.2 .reqifz ZIP archive containing
// <ExportBaseName(stage)>.reqif at the archive root plus any optional attachments.
func MarshalReqIFZ(stage *Stage, attachments ...ReqIFZAttachment) ([]byte, error) {
	xmlBytes, err := MarshalReqIFXML(stage)
	if err != nil {
		return nil, err
	}
	return PackReqIFZArchive(ExportBaseName(stage)+".reqif", xmlBytes, attachments...)
}

// MarshalReqIFZWithRenderingConf builds both the OMG ReqIF 1.2 .reqifz ZIP archive and its
// companion app/reqif rendering configuration Go stage file from a single consistent pass.
func MarshalReqIFZWithRenderingConf(stage *Stage, attachments ...ReqIFZAttachment) ([]byte, []byte, error) {
	xmlBytes, confBytes, err := MarshalReqIFWithRenderingConf(stage)
	if err != nil {
		return nil, nil, err
	}
	reqifzBytes, err := PackReqIFZArchive(ExportBaseName(stage)+".reqif", xmlBytes, attachments...)
	if err != nil {
		return nil, nil, err
	}
	return reqifzBytes, confBytes, nil
}

func marshalReqIFElement(reqifModel *reqif_xsd.REQ_IF) ([]byte, error) {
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

func effectiveSpecObjectTypeRendering(sot *SpecObjectType, useSmartDefaults bool) (isNodeExpanded, showIdentifier, showName, showRelations, isHeading bool) {
	if !useSmartDefaults {
		return sot.IsNodeExpanded, sot.ShowIdentifier, sot.ShowName, sot.ShowRelations, sot.IsHeading
	}
	isHeading = isHeadingSpecObjectTypeName(sot.Name)
	return true, false, false, !isHeading, isHeading
}

func effectiveAttrRendering(ad *AttributeDefinition, onSpecObjectType, ownerIsHeading bool, defaultRank int, useSmartDefaults bool) (showInTable, showInTitle, showInSubject bool, rank int) {
	if !useSmartDefaults {
		showTitle := ad.ShowInTitle
		// If a PUID attribute is shared onto a heading SpecObjectType, avoid duplicating PUID in heading titles unless explicitly the chapter name
		if ownerIsHeading && (ad.Name == "ReqIF.ForeignID" || ad.Name == "IE PUID" || ad.Name == "PUID") {
			showTitle = false
		}
		return ad.ShowInTable, showTitle, ad.ShowInSubject, ad.Rank
	}
	switch strings.TrimSpace(ad.Name) {
	case "ReqIF.ForeignID", "IE PUID", "PUID":
		return false, !ownerIsHeading, false, 1
	case "ReqIF.ChapterName", "ChapterName":
		return false, true, false, 1
	case "ReqIF.Text", "Text":
		return false, false, true, 2
	default:
		return onSpecObjectType, false, false, 2 + defaultRank
	}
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

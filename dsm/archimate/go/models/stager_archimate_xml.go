package models

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	button "github.com/fullstack-lang/gong/lib/button/go/models"
	load "github.com/fullstack-lang/gong/lib/load/go/models"
	buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
)

// ArchimateXMLFormat identifies the XML serialization dialect.
type ArchimateXMLFormat string

const (
	FormatArchiNative  ArchimateXMLFormat = "archi"
	FormatOpenExchange ArchimateXMLFormat = "exchange"
)

// DetectArchimateXMLFormat inspects the root XML element to distinguish Archi native (.archimate)
// from The Open Group ArchiMate 3.x Model Exchange Format (.xml).
func DetectArchimateXMLFormat(data []byte) (ArchimateXMLFormat, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return "", fmt.Errorf("invalid XML: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if strings.Contains(se.Name.Space, "archimatetool.com/archimate") {
			return FormatArchiNative, nil
		}
		if strings.Contains(se.Name.Space, "opengroup.org/xsd/archimate") {
			return FormatOpenExchange, nil
		}
		for _, attr := range se.Attr {
			if strings.Contains(attr.Value, "archimatetool.com/archimate") {
				return FormatArchiNative, nil
			}
			if strings.Contains(attr.Value, "opengroup.org/xsd/archimate") {
				return FormatOpenExchange, nil
			}
		}
		// Fallback heuristic on child tags seen in raw payload
		rawSample := string(data[:minInt(len(data), 4096)])
		if strings.Contains(rawSample, "archimate:") || strings.Contains(rawSample, "<folder ") {
			return FormatArchiNative, nil
		}
		if strings.Contains(rawSample, "<elements") || strings.Contains(rawSample, "identifier=") {
			return FormatOpenExchange, nil
		}
		return FormatArchiNative, nil
	}
	return "", fmt.Errorf("empty XML document")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ImportArchimateXML resets stage and loads either an Archi native (.archimate) file or an
// Open Group ArchiMate 3.x Model Exchange (.xml) file, auto-detecting the dialect.
func ImportArchimateXML(stage *Stage, data []byte) error {
	format, err := DetectArchimateXMLFormat(data)
	if err != nil {
		return err
	}
	stage.Reset()
	switch format {
	case FormatOpenExchange:
		err = parseOpenExchangeXMLIntoStage(stage, data)
	default:
		err = parseArchiNativeXMLIntoStage(stage, data)
	}
	if err != nil {
		return err
	}
	stage.ComputeReverseMaps()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
	return nil
}

// ExportBaseName derives a clean filename stem from the root ArchiMate Library name.
func ExportBaseName(stage *Stage) string {
	for _, lib := range stage.GetInstancesByOrder[*Library]() {
		if lib.IsRootLibrary && strings.TrimSpace(lib.Name) != "" {
			return sanitizeExportStem(lib.Name)
		}
	}
	for _, lib := range stage.GetInstancesByOrder[*Library]() {
		if strings.TrimSpace(lib.Name) != "" {
			return sanitizeExportStem(lib.Name)
		}
	}
	return "archimate_model"
}

func sanitizeExportStem(name string) string {
	s := strings.TrimSpace(name)
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "\\", "_")
	s = strings.ReplaceAll(s, ":", "_")
	if s == "" {
		return "archimate_model"
	}
	return s
}

// --- Browser UI Upload & Export Integration ---

type archiXMLUploadProxy struct {
	stager *Stager
}

func (p *archiXMLUploadProxy) OnFileUpload(uploadedFile *load.FileToUpload) error {
	if p == nil || p.stager == nil || uploadedFile == nil {
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(uploadedFile.Base64EncodedContent)
	if err != nil {
		return fmt.Errorf("failed decoding uploaded XML: %w", err)
	}
	p.stager.fileName = uploadedFile.GetName()
	p.stager.stage.OnInitCommitCallback = nil

	if err := ImportArchimateXML(p.stager.stage, decoded); err != nil {
		if p.stager.probeForm != nil {
			p.stager.probeForm.AddNotification(time.Now(),
				fmt.Sprintf("Failed importing %s: %v", uploadedFile.GetName(), err))
		}
		return err
	}

	p.stager.createViews()
	p.stager.stage.Commit()

	if p.stager.probeForm != nil {
		p.stager.probeForm.AddNotification(time.Now(),
			fmt.Sprintf("Imported ArchiMate XML %s (%d elements, %d relationships, %d views)",
				uploadedFile.GetName(),
				len(p.stager.stage.GetInstancesByOrder[*ArchimateElement]()),
				len(p.stager.stage.GetInstancesByOrder[*Relationship]()),
				len(p.stager.stage.GetInstancesByOrder[*Diagram]())))
	}
	return nil
}

func (stager *Stager) archimateXMLLoad() {
	if stager.xmlLoadStage == nil {
		return
	}
	stager.xmlLoadStage.Reset()
	(&load.Message{
		Name: "Load Archi (.archimate) or Exchange (.xml)",
	}).Stage(stager.xmlLoadStage)
	(&load.FileToUpload{
		Name:              "archimate_xml_upload",
		FileToUploadProxy: &archiXMLUploadProxy{stager: stager},
	}).Stage(stager.xmlLoadStage)
	stager.xmlLoadStage.Commit()
}

func (stager *Stager) archimateExportButtons() {
	if stager.exportButtonStage == nil {
		return
	}
	stager.exportButtonStage.Reset()

	layout := &button.Layout{}
	group := &button.Group{
		Percentage: 100,
		NbColumns:  2,
	}
	layout.Groups = append(layout.Groups, group)

	archiBtn := &button.Button{
		Name:                "ExportArchiNative",
		Label:               "Archi (.archimate)",
		Icon:                string(buttons.BUTTON_download),
		HasToolTip:          true,
		ToolTipText:         "Download Archi native XML (.archimate)",
		ToolTipPosition:     button.Above,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceFilled,
		Color:               button.MatButtonPaletteTypePrimary,
		OnClick: func() {
			stager.ExportArchiNativeXML()
		},
	}

	exchangeBtn := &button.Button{
		Name:                "ExportOpenExchange",
		Label:               "Exchange (.xml)",
		Icon:                string(buttons.BUTTON_code),
		HasToolTip:          true,
		ToolTipText:         "Download Open Group ArchiMate 3.x Model Exchange XML (.xml)",
		ToolTipPosition:     button.Above,
		MatButtonType:       button.MatButtonTypeBasic,
		MatButtonAppearance: button.MatButtonAppearanceOutlined,
		Color:               button.MatButtonPaletteTypePrimary,
		OnClick: func() {
			stager.ExportOpenExchangeXML()
		},
	}

	group.Buttons = append(group.Buttons, archiBtn, exchangeBtn)
	stager.exportButtonStage.StageBranch(layout)
	stager.exportButtonStage.Commit()
}

func (stager *Stager) activeExportLoadStage() *load.Stage {
	if stager.externalLoadStage != nil {
		return stager.externalLoadStage
	}
	if stager.xmlLoadStage != nil {
		return stager.xmlLoadStage
	}
	return stager.loadStage
}

func (stager *Stager) triggerBrowserDownload(fileName string, payload []byte) {
	ls := stager.activeExportLoadStage()
	if ls == nil {
		return
	}
	ls.Reset()
	dl := &load.FileToDownload{
		Name:                 fileName,
		Base64EncodedContent: base64.StdEncoding.EncodeToString(payload),
	}
	ls.StageBranch(dl)
	ls.Commit()

	if ls == stager.xmlLoadStage {
		stager.archimateXMLLoad()
	}
	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(),
			fmt.Sprintf("Exported %s (%d bytes)", fileName, len(payload)))
	}
}

// ExportArchiNativeXML marshals the current stage to Archi native .archimate XML and triggers browser download.
func (stager *Stager) ExportArchiNativeXML() {
	xmlBytes, err := MarshalArchiNativeXML(stager.stage)
	if err != nil {
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Archi XML export failed: %v", err))
		}
		return
	}
	stager.triggerBrowserDownload(ExportBaseName(stager.stage)+".archimate", xmlBytes)
}

// ExportOpenExchangeXML marshals the current stage to Open Group ArchiMate 3.x Exchange XML and triggers browser download.
func (stager *Stager) ExportOpenExchangeXML() {
	xmlBytes, err := MarshalOpenExchangeXML(stager.stage)
	if err != nil {
		if stager.probeForm != nil {
			stager.probeForm.AddNotification(time.Now(), fmt.Sprintf("Open Exchange XML export failed: %v", err))
		}
		return
	}
	stager.triggerBrowserDownload(ExportBaseName(stager.stage)+".xml", xmlBytes)
}

// --- Archi Native (.archimate) XML Parser & Serializer ---

type archiNativeModelXML struct {
	Name       string               `xml:"name,attr"`
	ID         string               `xml:"id,attr"`
	Version    string               `xml:"version,attr"`
	Purpose    string               `xml:"purpose"`
	Folders    []archiNativeFolder  `xml:"folder"`
	Properties []archiNativePropXML `xml:"property"`
}

type archiNativePropXML struct {
	Key   string `xml:"key,attr"`
	Value string `xml:"value,attr"`
}

type archiNativeFolder struct {
	Name          string               `xml:"name,attr"`
	ID            string               `xml:"id,attr"`
	Type          string               `xml:"type,attr"`
	Documentation string               `xml:"documentation"`
	Folders       []archiNativeFolder  `xml:"folder"`
	Elements      []archiNativeElemXML `xml:"element"`
	Properties    []archiNativePropXML `xml:"property"`
}

type archiNativeElemXML struct {
	XSIType              string                `xml:"type,attr"`
	Name                 string                `xml:"name,attr"`
	ID                   string                `xml:"id,attr"`
	Source               string                `xml:"source,attr"`
	Target               string                `xml:"target,attr"`
	AccessType           string                `xml:"accessType,attr"`
	Strength             string                `xml:"strength,attr"`
	Directed             string                `xml:"directed,attr"`
	Viewpoint            string                `xml:"viewpoint,attr"`
	ConnectionRouterType string                `xml:"connectionRouterType,attr"`
	Background           int                   `xml:"background,attr"`
	Profiles             string                `xml:"profiles,attr"`
	Documentation        string                `xml:"documentation"`
	Properties           []archiNativePropXML  `xml:"property"`
	Children             []archiNativeChildXML `xml:"child"`
}

// extractRawAndXSIAttr differentiates xsi:type from unqualified type="..." (e.g. Junction type="or")
// because Go's encoding/xml struct tag `xml:"type,attr"` matches the last attribute named "type".
type rawElementStartAttrs struct {
	xsiType   string
	plainType string
}

func scanArchiElementTypeAttrs(data []byte) map[string]rawElementStartAttrs {
	res := make(map[string]rawElementStartAttrs)
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		var id, xsiT, plainT string
		for _, a := range se.Attr {
			switch {
			case a.Name.Local == "id" && a.Name.Space == "":
				id = a.Value
			case a.Name.Local == "type" && (strings.Contains(a.Name.Space, "XMLSchema-instance") || a.Name.Space == "xsi"):
				xsiT = a.Value
			case a.Name.Local == "type" && a.Name.Space == "":
				plainT = a.Value
			}
		}
		if id != "" && (xsiT != "" || plainT != "") {
			res[id] = rawElementStartAttrs{xsiType: xsiT, plainType: plainT}
		}
	}
	return res
}

type archiNativeBoundsXML struct {
	X      float64 `xml:"x,attr"`
	Y      float64 `xml:"y,attr"`
	Width  float64 `xml:"width,attr"`
	Height float64 `xml:"height,attr"`
}

type archiNativeBendpointXML struct {
	StartX *float64 `xml:"startX,attr"`
	StartY *float64 `xml:"startY,attr"`
	EndX   *float64 `xml:"endX,attr"`
	EndY   *float64 `xml:"endY,attr"`
	X      *float64 `xml:"x,attr"`
	Y      *float64 `xml:"y,attr"`
}

type archiNativeConnXML struct {
	XSIType               string                    `xml:"type,attr"`
	ID                    string                    `xml:"id,attr"`
	Name                  string                    `xml:"name,attr"`
	Source                string                    `xml:"source,attr"`
	Target                string                    `xml:"target,attr"`
	ArchimateRelationship string                    `xml:"archimateRelationship,attr"`
	LegacyRelationship    string                    `xml:"relationship,attr"`
	LineColor             string                    `xml:"lineColor,attr"`
	LineWidth             float64                   `xml:"lineWidth,attr"`
	FontColor             string                    `xml:"fontColor,attr"`
	TextPosition          int                       `xml:"textPosition,attr"`
	Documentation         string                    `xml:"documentation"`
	Bendpoints            []archiNativeBendpointXML `xml:"bendpoint"`
	Properties            []archiNativePropXML      `xml:"property"`
}

type archiNativeChildXML struct {
	XSIType           string                 `xml:"type,attr"`
	ID                string                 `xml:"id,attr"`
	Name              string                 `xml:"name,attr"`
	ArchimateElement  string                 `xml:"archimateElement,attr"`
	ReferencedModel   string                 `xml:"model,attr"`
	TargetConnections string                 `xml:"targetConnections,attr"`
	FillColor         string                 `xml:"fillColor,attr"`
	LineColor         string                 `xml:"lineColor,attr"`
	FontColor         string                 `xml:"fontColor,attr"`
	LineWidth         float64                `xml:"lineWidth,attr"`
	Alpha             int                    `xml:"alpha,attr"`
	TextAlignment     int                    `xml:"textAlignment,attr"`
	TextPosition      int                    `xml:"textPosition,attr"`
	BorderType        int                    `xml:"borderType,attr"`
	Locked            bool                   `xml:"locked,attr"`
	ImagePath         string                 `xml:"imagePath,attr"`
	Content           string                 `xml:"content"`
	Notes             string                 `xml:"notes"`
	Documentation     string                 `xml:"documentation"`
	Bounds            archiNativeBoundsXML   `xml:"bounds"`
	SourceConnections []archiNativeConnXML   `xml:"sourceConnection"`
	Children          []archiNativeChildXML  `xml:"child"`
	Properties        []archiNativePropXML   `xml:"property"`
}

func stageArchiProperties(stage *Stage, root *Library, raw []archiNativePropXML) []*Property {
	if len(raw) == 0 {
		return nil
	}
	out := make([]*Property, 0, len(raw))
	for _, rp := range raw {
		p := (&Property{
			Name:  rp.Key,
			Value: rp.Value,
		}).Stage(stage)
		p.SetOwningLibrary(root)
		out = append(out, p)
	}
	return out
}

func parseArchiNativeXMLIntoStage(stage *Stage, data []byte) error {
	typeMap := scanArchiElementTypeAttrs(data)

	var doc archiNativeModelXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("failed unmarshalling Archi .archimate XML: %w", err)
	}

	modelName := strings.TrimSpace(doc.Name)
	if modelName == "" {
		modelName = "ArchiMate Model"
	}
	modelID := strings.TrimSpace(doc.ID)
	if modelID == "" {
		modelID = "id-model-root"
	}
	version := strings.TrimSpace(doc.Version)
	if version == "" {
		version = "5.0.0"
	}

	root := (&Library{
		Name:                  modelName,
		ArchimateID:           modelID,
		Version:               version,
		Purpose:               doc.Purpose,
		IsRootLibrary:         true,
		IsExpanded:            true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:     7.6,
	}).Stage(stage)
	root.Properties = stageArchiProperties(stage, root, doc.Properties)

	elemByID := make(map[string]*ArchimateElement)
	relByID := make(map[string]*Relationship)
	diagByID := make(map[string]*Diagram)

	type pendingRel struct {
		rel      *Relationship
		sourceID string
		targetID string
	}
	type pendingDiag struct {
		diag *Diagram
		raw  archiNativeElemXML
	}
	var pendingRels []pendingRel
	var pendingDiags []pendingDiag

	var buildFolder func(rf archiNativeFolder) *Folder
	buildFolder = func(rf archiNativeFolder) *Folder {
		ft := FolderType(strings.TrimSpace(rf.Type))
		if ft == "" {
			ft = FolderUser
		}
		f := (&Folder{
			Name:          rf.Name,
			ArchimateID:   rf.ID,
			FolderType:    ft,
			Documentation: rf.Documentation,
		}).Stage(stage)
		f.SetOwningLibrary(root)
		f.Properties = stageArchiProperties(stage, root, rf.Properties)

		for _, sub := range rf.Folders {
			sf := buildFolder(sub)
			f.SubFolders = append(f.SubFolders, sf)
		}

		for _, re := range rf.Elements {
			xsiType := re.XSIType
			plainType := ""
			if attrs, ok := typeMap[re.ID]; ok {
				if attrs.xsiType != "" {
					xsiType = attrs.xsiType
				}
				plainType = attrs.plainType
			}
			shortType := xsiType
			if idx := strings.LastIndex(shortType, ":"); idx != -1 {
				shortType = shortType[idx+1:]
			}

			// 1. Diagram Models (ArchimateDiagramModel, SketchModel, CanvasModel)
			if shortType == string(DiagramKindArchimate) ||
				shortType == string(DiagramKindSketch) ||
				shortType == string(DiagramKindCanvas) {
				kind := DiagramKind(shortType)
				vp := ParseViewpointAlias(re.Viewpoint)
				diag := (&Diagram{
					Name:                 re.Name,
					ArchimateID:          re.ID,
					DiagramKind:          kind,
					Viewpoint:            vp,
					ConnectionRouterType: re.ConnectionRouterType,
					Background:           re.Background,
					Documentation:        re.Documentation,
					IsEditable_:          true,
					Width:                1400,
					Height:               900,
					DefaultBoxWidth:      140,
					DefaultBoxHeigth:     60,
				}).Stage(stage)
				diag.SetOwningLibrary(root)
				diag.Properties = stageArchiProperties(stage, root, re.Properties)
				f.Diagrams = append(f.Diagrams, diag)
				root.Diagrams = append(root.Diagrams, diag)
				if re.ID != "" {
					diagByID[re.ID] = diag
				}
				pendingDiags = append(pendingDiags, pendingDiag{diag: diag, raw: re})
				continue
			}

			// 2. Relationships
			if rt, isRel := ParseRelationshipTypeAlias(xsiType); isRel && (re.Source != "" || re.Target != "" || strings.HasSuffix(shortType, "Relationship")) {
				acc := AccessWrite
				switch strings.TrimSpace(re.AccessType) {
				case "1", "Read", "read":
					acc = AccessRead
				case "2", "Access", "access":
					acc = AccessAccess
				case "3", "ReadWrite", "readWrite":
					acc = AccessReadWrite
				}
				rel := (&Relationship{
					Name:              re.Name,
					ArchimateID:       re.ID,
					RelationshipType:  rt,
					AccessType:        acc,
					InfluenceStrength: re.Strength,
					IsDirected:        strings.EqualFold(re.Directed, "true") || re.Directed == "1",
					Documentation:     re.Documentation,
				}).Stage(stage)
				rel.SetOwningLibrary(root)
				rel.Properties = stageArchiProperties(stage, root, re.Properties)
				f.Relationships = append(f.Relationships, rel)
				root.Relationships = append(root.Relationships, rel)
				if re.ID != "" {
					relByID[re.ID] = rel
				}
				pendingRels = append(pendingRels, pendingRel{
					rel:      rel,
					sourceID: re.Source,
					targetID: re.Target,
				})
				continue
			}

			// 3. ArchiMate Elements
			et, jt, ok := ParseElementTypeAlias(xsiType)
			if !ok {
				et = ElementApplicationComponent
			}
			if et == ElementJunction && strings.EqualFold(plainType, "or") {
				jt = JunctionOr
			}
			el := (&ArchimateElement{
				Name:          re.Name,
				ArchimateID:   re.ID,
				Layer:         LayerForElementType(et),
				ElementType:   et,
				JunctionType:  jt,
				Documentation: re.Documentation,
			}).Stage(stage)
			el.SetOwningLibrary(root)
			el.Properties = stageArchiProperties(stage, root, re.Properties)
			f.Elements = append(f.Elements, el)
			root.Elements = append(root.Elements, el)
			if re.ID != "" {
				elemByID[re.ID] = el
			}
		}

		return f
	}

	for _, rf := range doc.Folders {
		f := buildFolder(rf)
		root.Folders = append(root.Folders, f)
	}

	// Resolve relationship endpoints (element or relationship)
	for _, pr := range pendingRels {
		if el, ok := elemByID[pr.sourceID]; ok {
			pr.rel.Source = el
		} else if r, ok := relByID[pr.sourceID]; ok {
			pr.rel.SourceRelationship = r
		}
		if el, ok := elemByID[pr.targetID]; ok {
			pr.rel.Target = el
		} else if r, ok := relByID[pr.targetID]; ok {
			pr.rel.TargetRelationship = r
		}
	}

	// Materialize all visual children & connections inside each diagram
	for dIdx, pd := range pendingDiags {
		diag := pd.diag
		if dIdx == 0 {
			diag.IsChecked = true
		}

		visualByID := make(map[string]any)
		connByID := make(map[string]*ConnectionShape)
		type deferredConn struct {
			raw archiNativeConnXML
		}
		var conns []deferredConn

		var walkChild func(rc archiNativeChildXML, parentX, parentY float64, parentShape any)
		walkChild = func(rc archiNativeChildXML, parentX, parentY float64, parentShape any) {
			xsiType := rc.XSIType
			plainType := 0
			if attrs, ok := typeMap[rc.ID]; ok {
				if attrs.xsiType != "" {
					xsiType = attrs.xsiType
				}
				if attrs.plainType != "" {
					if v, err := strconv.Atoi(attrs.plainType); err == nil {
						plainType = v
					}
				}
			}
			shortT := xsiType
			if idx := strings.LastIndex(shortT, ":"); idx != -1 {
				shortT = shortT[idx+1:]
			}

			absX := parentX + rc.Bounds.X
			absY := parentY + rc.Bounds.Y
			w := rc.Bounds.Width
			h := rc.Bounds.Height

			var created any

			switch shortT {
			case "DiagramObject":
				el := elemByID[rc.ArchimateElement]
				if el != nil {
					if w <= 0 {
						if el.ElementType == ElementJunction {
							w = 18
						} else {
							w = 120
						}
					}
					if h <= 0 {
						if el.ElementType == ElementJunction {
							h = 18
						} else {
							h = 55
						}
					}
					es := (&ElementShape{
						Name:          el.Name + "-" + diag.Name,
						ArchimateID:   rc.ID,
						Element:       el,
						TextAlignment: rc.TextAlignment,
						TextPosition:  rc.TextPosition,
						FigureType:    plainType,
					}).Stage(stage)
					es.SetReceiver(es)
					es.SetX(absX)
					es.SetY(absY)
					es.SetWidth(w)
					es.SetHeight(h)
					es.Properties = stageArchiProperties(stage, root, rc.Properties)
					applyArchiRectColorOverrides(es, rc.FillColor, rc.LineColor, rc.FontColor, rc.LineWidth, rc.Alpha)
					if pes, ok := parentShape.(*ElementShape); ok {
						es.ParentElementShape = pes
					} else if pgs, ok := parentShape.(*DiagramGroupShape); ok {
						es.ParentGroupShape = pgs
					}
					diag.Element_Shapes = append(diag.Element_Shapes, es)
					created = es
				}

			case "Group", "CanvasModelBlock":
				if w <= 0 {
					w = 360
				}
				if h <= 0 {
					h = 200
				}
				lbl := rc.Name
				if lbl == "" && rc.Content != "" {
					lbl = rc.Content
				}
				gs := (&DiagramGroupShape{
					Name:          lbl + "-" + diag.Name,
					ArchimateID:   rc.ID,
					Label:         lbl,
					Documentation: firstNonEmpty(rc.Documentation, rc.Content),
					BorderType:    rc.BorderType,
					TextAlignment: rc.TextAlignment,
					TextPosition:  rc.TextPosition,
					IsLocked:      rc.Locked,
				}).Stage(stage)
				gs.SetReceiver(gs)
				gs.SetX(absX)
				gs.SetY(absY)
				gs.SetWidth(w)
				gs.SetHeight(h)
				gs.Properties = stageArchiProperties(stage, root, rc.Properties)
				applyArchiRectColorOverrides(gs, rc.FillColor, rc.LineColor, rc.FontColor, rc.LineWidth, rc.Alpha)
				if pgs, ok := parentShape.(*DiagramGroupShape); ok {
					gs.ParentGroupShape = pgs
				} else if pes, ok := parentShape.(*ElementShape); ok {
					gs.ParentElementShape = pes
				}
				diag.Group_Shapes = append(diag.Group_Shapes, gs)
				created = gs

			default:
				// Note, DiagramModelReference, SketchModelSticky, SketchModelActor, CanvasModelSticky, CanvasModelImage
				vk := VisualKindNote
				content := rc.Content
				var refDiag *Diagram
				switch shortT {
				case "DiagramModelReference":
					vk = VisualKindDiagramRef
					refDiag = diagByID[rc.ReferencedModel]
					if content == "" && refDiag != nil {
						content = refDiag.Name
					}
				case "SketchModelSticky":
					vk = VisualKindSketchSticky
				case "SketchModelActor":
					vk = VisualKindSketchActor
					if content == "" {
						content = rc.Name
					}
				case "CanvasModelSticky":
					vk = VisualKindCanvasSticky
				case "CanvasModelImage":
					vk = VisualKindCanvasImage
				}
				if w <= 0 {
					w = 180
				}
				if h <= 0 {
					h = 80
				}
				ns := (&DiagramNoteShape{
					Name:              firstNonEmpty(rc.Name, fmt.Sprintf("%s-%s-%d", vk, diag.Name, len(diag.Note_Shapes)+1)),
					ArchimateID:       rc.ID,
					VisualKind:        vk,
					Content:           content,
					Notes:             rc.Notes,
					ReferencedDiagram: refDiag,
					BorderType:        rc.BorderType,
					TextAlignment:     rc.TextAlignment,
					TextPosition:      rc.TextPosition,
					IsLocked:          rc.Locked,
					ImagePath:         rc.ImagePath,
				}).Stage(stage)
				ns.SetReceiver(ns)
				ns.SetX(absX)
				ns.SetY(absY)
				ns.SetWidth(w)
				ns.SetHeight(h)
				ns.Properties = stageArchiProperties(stage, root, rc.Properties)
				applyArchiRectColorOverrides(ns, rc.FillColor, rc.LineColor, rc.FontColor, rc.LineWidth, rc.Alpha)
				if pgs, ok := parentShape.(*DiagramGroupShape); ok {
					ns.ParentGroupShape = pgs
				} else if pes, ok := parentShape.(*ElementShape); ok {
					ns.ParentElementShape = pes
				}
				diag.Note_Shapes = append(diag.Note_Shapes, ns)
				created = ns
			}

			if rc.ID != "" && created != nil {
				visualByID[rc.ID] = created
			}
			for _, sc := range rc.SourceConnections {
				if sc.Source == "" {
					sc.Source = rc.ID
				}
				conns = append(conns, deferredConn{raw: sc})
			}

			nextParent := created
			if nextParent == nil {
				nextParent = parentShape
			}
			for _, sub := range rc.Children {
				walkChild(sub, absX, absY, nextParent)
			}
		}

		for _, topChild := range pd.raw.Children {
			walkChild(topChild, 0, 0, nil)
		}

		// Second pass on diagram: materialize ConnectionShapes now that every visual object has an absolute RectShape
		isManhattan := strings.TrimSpace(diag.ConnectionRouterType) == "1"
		for cIdx, dc := range conns {
			sc := dc.raw
			srcVis := visualByID[sc.Source]
			dstVis := visualByID[sc.Target]
			if srcVis == nil || dstVis == nil {
				continue
			}

			relID := firstNonEmpty(sc.ArchimateRelationship, sc.LegacyRelationship)
			var rel *Relationship
			if relID != "" {
				rel = relByID[relID]
			}

			lineStyle := 0
			if attrs, ok := typeMap[sc.ID]; ok && attrs.plainType != "" {
				if v, err := strconv.Atoi(attrs.plainType); err == nil {
					lineStyle = v
				}
			}

			cs := (&ConnectionShape{
				Name:          firstNonEmpty(sc.Name, fmt.Sprintf("Conn-%s-%d", diag.Name, cIdx+1)),
				ArchimateID:   sc.ID,
				Label:         sc.Name,
				Documentation: sc.Documentation,
				Relationship:  rel,
				IsOrthogonal:  isManhattan && len(sc.Bendpoints) == 0,
				LineStyle:     lineStyle,
				TextPosition:  sc.TextPosition,
			}).Stage(stage)
			cs.Properties = stageArchiProperties(stage, root, sc.Properties)
			applyArchiLinkColorOverrides(cs, sc.LineColor, sc.FontColor, sc.LineWidth)

			bindConnectionEndpoint(cs, srcVis, true)
			bindConnectionEndpoint(cs, dstVis, false)

			srcRect := cs.SourceRectShape()
			dstRect := cs.TargetRectShape()
			if srcRect != nil && dstRect != nil {
				scx := srcRect.GetX() + srcRect.GetWidth()/2.0
				scy := srcRect.GetY() + srcRect.GetHeight()/2.0
				tcx := dstRect.GetX() + dstRect.GetWidth()/2.0
				tcy := dstRect.GetY() + dstRect.GetHeight()/2.0

				for bIdx, bp := range sc.Bendpoints {
					var bx, by float64
					switch {
					case bp.StartX != nil || bp.StartY != nil:
						dx, dy := 0.0, 0.0
						if bp.StartX != nil {
							dx = *bp.StartX
						}
						if bp.StartY != nil {
							dy = *bp.StartY
						}
						bx = scx + dx
						by = scy + dy
					case bp.EndX != nil || bp.EndY != nil:
						dx, dy := 0.0, 0.0
						if bp.EndX != nil {
							dx = *bp.EndX
						}
						if bp.EndY != nil {
							dy = *bp.EndY
						}
						bx = tcx + dx
						by = tcy + dy
					case bp.X != nil || bp.Y != nil:
						if bp.X != nil {
							bx = *bp.X
						}
						if bp.Y != nil {
							by = *bp.Y
						}
					default:
						bx = (scx + tcx) / 2.0
						by = (scy + tcy) / 2.0
					}

					cps := (&ControlPointShape{
						Name:         fmt.Sprintf("bp-%s-%d", cs.ArchimateID, bIdx+1),
						AbsX:         bx,
						AbsY:         by,
						HasAbsCoords: true,
					}).Stage(stage)
					cps.SyncRelativeFromAbs(srcRect, dstRect)
					cs.ControlPointShapes = append(cs.ControlPointShapes, cps)
				}
			}

			diag.Connection_Shapes = append(diag.Connection_Shapes, cs)
			if sc.ID != "" {
				connByID[sc.ID] = cs
			}
		}
		_ = connByID
	}

	return nil
}

func bindConnectionEndpoint(cs *ConnectionShape, target any, isSource bool) {
	switch x := target.(type) {
	case *ElementShape:
		if isSource {
			cs.SourceElementShape = x
		} else {
			cs.TargetElementShape = x
		}
	case *DiagramGroupShape:
		if isSource {
			cs.SourceGroupShape = x
		} else {
			cs.TargetGroupShape = x
		}
	case *DiagramNoteShape:
		if isSource {
			cs.SourceNoteShape = x
		} else {
			cs.TargetNoteShape = x
		}
	}
}

func applyArchiRectColorOverrides(r RectShapeInterface, fill, line, font string, lineWidth float64, alpha int) {
	if fill == "" && line == "" && font == "" && lineWidth <= 0 && alpha <= 0 {
		return
	}
	r.SetIsPresentationOverridden(true)
	if fill != "" {
		r.SetColor(fill)
	}
	if alpha > 0 {
		r.SetFillOpacity(math.Min(1.0, math.Max(0.05, float64(alpha)/255.0)))
	} else {
		r.SetFillOpacity(0.95)
	}
	if line != "" {
		r.SetStroke(line)
	}
	if lineWidth > 0 {
		r.SetStrokeWidth(lineWidth)
	} else {
		r.SetStrokeWidth(1.3)
	}
	r.SetStrokeOpacity(1.0)
	if font != "" {
		r.SetFontColor(font)
	}
}

func applyArchiLinkColorOverrides(l LinkShapeInterface, line, font string, lineWidth float64) {
	if line == "" && font == "" && lineWidth <= 0 {
		return
	}
	l.SetIsPresentationOverridden(true)
	if line != "" {
		l.SetStroke(line)
	}
	if lineWidth > 0 {
		l.SetStrokeWidth(lineWidth)
	} else {
		l.SetStrokeWidth(1.4)
	}
	l.SetStrokeOpacity(1.0)
	if font != "" {
		l.SetFontColor(font)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// MarshalArchiNativeXML serializes stage into a complete, Archi 5.x-compatible .archimate XML document.
func MarshalArchiNativeXML(stage *Stage) ([]byte, error) {
	var root *Library
	for _, lib := range stage.GetInstancesByOrder[*Library]() {
		if lib.IsRootLibrary {
			root = lib
			break
		}
	}
	if root == nil {
		libs := stage.GetInstancesByOrder[*Library]()
		if len(libs) > 0 {
			root = libs[0]
		}
	}

	modelName := "ArchiMate Model"
	modelID := "id-model-root"
	version := "5.0.0"
	purpose := ""
	var modelProps []*Property
	var topFolders []*Folder
	if root != nil {
		if root.Name != "" {
			modelName = root.Name
		}
		if root.ArchimateID != "" {
			modelID = root.ArchimateID
		}
		if root.Version != "" {
			version = root.Version
		}
		purpose = root.Purpose
		modelProps = root.Properties
		topFolders = root.Folders
	}

	// Ensure every object has a deterministic ID even if Marshal is invoked before a Stager commit
	ensureAllIDsForExport(stage)

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&sb, `<archimate:model xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:archimate="http://www.archimatetool.com/archimate" name="%s" id="%s" version="%s">`+"\n",
		xmlAttrEscape(modelName), xmlAttrEscape(modelID), xmlAttrEscape(version))

	// Determine elements/relations/views already assigned to folders; synthesize canonical folders if stage was built directly in Go without folders
	folderedEls := make(map[*ArchimateElement]bool)
	folderedRels := make(map[*Relationship]bool)
	folderedDiags := make(map[*Diagram]bool)
	var markFoldered func(f *Folder)
	markFoldered = func(f *Folder) {
		if f == nil {
			return
		}
		for _, el := range f.Elements {
			folderedEls[el] = true
		}
		for _, rel := range f.Relationships {
			folderedRels[rel] = true
		}
		for _, d := range f.Diagrams {
			folderedDiags[d] = true
		}
		for _, sf := range f.SubFolders {
			markFoldered(sf)
		}
	}
	for _, f := range topFolders {
		markFoldered(f)
	}

	if len(topFolders) > 0 {
		for _, f := range topFolders {
			if f != nil {
				writeArchiNativeFolder(&sb, f, "  ", folderedEls, folderedRels, folderedDiags, stage)
			}
		}
	} else {
		// Synthesize canonical Archi folders on the fly
		synthTypes := []FolderType{
			FolderStrategy, FolderBusiness, FolderApplication, FolderTechnology,
			FolderMotivation, FolderImplementationMigration, FolderOther, FolderRelations, FolderDiagrams,
		}
		for _, ft := range synthTypes {
			temp := &Folder{
				Name:        CanonicalFolderName(ft),
				ArchimateID: "id-folder-" + string(ft),
				FolderType:  ft,
			}
			writeArchiNativeFolder(&sb, temp, "  ", folderedEls, folderedRels, folderedDiags, stage)
		}
	}

	if strings.TrimSpace(purpose) != "" {
		fmt.Fprintf(&sb, "  <purpose>%s</purpose>\n", html.EscapeString(purpose))
	}
	writeArchiNativeProps(&sb, modelProps, "  ")
	sb.WriteString("</archimate:model>\n")
	return []byte(sb.String()), nil
}

func ensureAllIDsForExport(stage *Stage) {
	for i, f := range stage.GetInstancesByOrder[*Folder]() {
		if f.ArchimateID == "" {
			f.ArchimateID = deterministicArchimateID("folder", i+1, f.Name)
		}
	}
	for i, el := range stage.GetInstancesByOrder[*ArchimateElement]() {
		if el.ElementType == "" {
			el.ElementType = ElementApplicationComponent
		}
		if el.ArchimateID == "" {
			el.ArchimateID = deterministicArchimateID("elem", i+1, el.Name)
		}
	}
	for i, rel := range stage.GetInstancesByOrder[*Relationship]() {
		if rel.RelationshipType == "" {
			rel.RelationshipType = RelAssociation
		}
		if rel.ArchimateID == "" {
			rel.ArchimateID = deterministicArchimateID("rel", i+1, rel.Name)
		}
	}
	for i, d := range stage.GetInstancesByOrder[*Diagram]() {
		if d.DiagramKind == "" {
			d.DiagramKind = DiagramKindArchimate
		}
		if d.ArchimateID == "" {
			d.ArchimateID = deterministicArchimateID("view", i+1, d.Name)
		}
		for j, es := range d.Element_Shapes {
			if es != nil && es.ArchimateID == "" {
				es.ArchimateID = deterministicArchimateID(fmt.Sprintf("dobj%d", i+1), j+1, es.Name)
			}
		}
		for j, gs := range d.Group_Shapes {
			if gs != nil && gs.ArchimateID == "" {
				gs.ArchimateID = deterministicArchimateID(fmt.Sprintf("grp%d", i+1), j+1, gs.Label)
			}
		}
		for j, ns := range d.Note_Shapes {
			if ns != nil && ns.ArchimateID == "" {
				ns.ArchimateID = deterministicArchimateID(fmt.Sprintf("note%d", i+1), j+1, ns.Name)
			}
		}
		for j, cs := range d.Connection_Shapes {
			if cs != nil && cs.ArchimateID == "" {
				cs.ArchimateID = deterministicArchimateID(fmt.Sprintf("conn%d", i+1), j+1, cs.Name)
			}
		}
	}
}

func writeArchiNativeFolder(
	sb *strings.Builder,
	f *Folder,
	indent string,
	folderedEls map[*ArchimateElement]bool,
	folderedRels map[*Relationship]bool,
	folderedDiags map[*Diagram]bool,
	stage *Stage,
) {
	typeAttr := ""
	if f.FolderType != "" && f.FolderType != FolderUser {
		typeAttr = fmt.Sprintf(` type="%s"`, xmlAttrEscape(string(f.FolderType)))
	}
	fmt.Fprintf(sb, `%s<folder name="%s" id="%s"%s>`+"\n",
		indent, xmlAttrEscape(f.Name), xmlAttrEscape(f.ArchimateID), typeAttr)

	childIndent := indent + "  "
	for _, sf := range f.SubFolders {
		if sf != nil {
			writeArchiNativeFolder(sb, sf, childIndent, folderedEls, folderedRels, folderedDiags, stage)
		}
	}

	// Collect elements directly in f plus any unfoldered elements matching f's canonical FolderType
	els := append([]*ArchimateElement{}, f.Elements...)
	if f.FolderType != FolderUser {
		for _, cand := range stage.GetInstancesByOrder[*ArchimateElement]() {
			if !folderedEls[cand] && DefaultFolderTypeForElement(cand.ElementType) == f.FolderType {
				els = append(els, cand)
				folderedEls[cand] = true
			}
		}
	}
	for _, el := range els {
		if el != nil {
			writeArchiNativeElement(sb, el, childIndent)
		}
	}

	rels := append([]*Relationship{}, f.Relationships...)
	if f.FolderType == FolderRelations {
		for _, cand := range stage.GetInstancesByOrder[*Relationship]() {
			if !folderedRels[cand] {
				rels = append(rels, cand)
				folderedRels[cand] = true
			}
		}
	}
	for _, rel := range rels {
		if rel != nil {
			writeArchiNativeRelationship(sb, rel, childIndent)
		}
	}

	diags := append([]*Diagram{}, f.Diagrams...)
	if f.FolderType == FolderDiagrams {
		for _, cand := range stage.GetInstancesByOrder[*Diagram]() {
			if !folderedDiags[cand] {
				diags = append(diags, cand)
				folderedDiags[cand] = true
			}
		}
	}
	for _, d := range diags {
		if d != nil {
			writeArchiNativeDiagram(sb, d, childIndent)
		}
	}

	if strings.TrimSpace(f.Documentation) != "" {
		fmt.Fprintf(sb, "%s<documentation>%s</documentation>\n", childIndent, html.EscapeString(f.Documentation))
	}
	writeArchiNativeProps(sb, f.Properties, childIndent)
	fmt.Fprintf(sb, "%s</folder>\n", indent)
}

func writeArchiNativeElement(sb *strings.Builder, el *ArchimateElement, indent string) {
	extra := ""
	if el.ElementType == ElementJunction && el.JunctionType == JunctionOr {
		extra += ` type="or"`
	}
	nameAttr := ""
	if el.Name != "" {
		nameAttr = fmt.Sprintf(` name="%s"`, xmlAttrEscape(el.Name))
	}
	hasChildren := strings.TrimSpace(el.Documentation) != "" || len(el.Properties) > 0
	if !hasChildren {
		fmt.Fprintf(sb, `%s<element xsi:type="archimate:%s"%s id="%s"%s/>`+"\n",
			indent, xmlAttrEscape(string(el.ElementType)), nameAttr, xmlAttrEscape(el.ArchimateID), extra)
		return
	}
	fmt.Fprintf(sb, `%s<element xsi:type="archimate:%s"%s id="%s"%s>`+"\n",
		indent, xmlAttrEscape(string(el.ElementType)), nameAttr, xmlAttrEscape(el.ArchimateID), extra)
	if strings.TrimSpace(el.Documentation) != "" {
		fmt.Fprintf(sb, "%s  <documentation>%s</documentation>\n", indent, html.EscapeString(el.Documentation))
	}
	writeArchiNativeProps(sb, el.Properties, indent+"  ")
	fmt.Fprintf(sb, "%s</element>\n", indent)
}

func writeArchiNativeRelationship(sb *strings.Builder, rel *Relationship, indent string) {
	srcID := ""
	if rel.Source != nil {
		srcID = rel.Source.ArchimateID
	} else if rel.SourceRelationship != nil {
		srcID = rel.SourceRelationship.ArchimateID
	}
	dstID := ""
	if rel.Target != nil {
		dstID = rel.Target.ArchimateID
	} else if rel.TargetRelationship != nil {
		dstID = rel.TargetRelationship.ArchimateID
	}
	if srcID == "" || dstID == "" {
		return
	}

	var attrs strings.Builder
	if rel.Name != "" {
		fmt.Fprintf(&attrs, ` name="%s"`, xmlAttrEscape(rel.Name))
	}
	fmt.Fprintf(&attrs, ` id="%s" source="%s" target="%s"`,
		xmlAttrEscape(rel.ArchimateID), xmlAttrEscape(srcID), xmlAttrEscape(dstID))

	if rel.RelationshipType == RelAccess {
		switch rel.AccessType {
		case AccessRead:
			attrs.WriteString(` accessType="1"`)
		case AccessAccess:
			attrs.WriteString(` accessType="2"`)
		case AccessReadWrite:
			attrs.WriteString(` accessType="3"`)
		}
	}
	if rel.RelationshipType == RelInfluence && rel.InfluenceStrength != "" {
		fmt.Fprintf(&attrs, ` strength="%s"`, xmlAttrEscape(rel.InfluenceStrength))
	}
	if rel.RelationshipType == RelAssociation && rel.IsDirected {
		attrs.WriteString(` directed="true"`)
	}

	xsiType := ArchiRelationshipXSIType(rel.RelationshipType)
	hasChildren := strings.TrimSpace(rel.Documentation) != "" || len(rel.Properties) > 0
	if !hasChildren {
		fmt.Fprintf(sb, `%s<element xsi:type="%s"%s/>`+"\n", indent, xsiType, attrs.String())
		return
	}
	fmt.Fprintf(sb, `%s<element xsi:type="%s"%s>`+"\n", indent, xsiType, attrs.String())
	if strings.TrimSpace(rel.Documentation) != "" {
		fmt.Fprintf(sb, "%s  <documentation>%s</documentation>\n", indent, html.EscapeString(rel.Documentation))
	}
	writeArchiNativeProps(sb, rel.Properties, indent+"  ")
	fmt.Fprintf(sb, "%s</element>\n", indent)
}

func visualShapeID(v any) string {
	switch x := v.(type) {
	case *ElementShape:
		return x.ArchimateID
	case *DiagramGroupShape:
		return x.ArchimateID
	case *DiagramNoteShape:
		return x.ArchimateID
	default:
		return ""
	}
}

func writeArchiNativeDiagram(sb *strings.Builder, d *Diagram, indent string) {
	kind := d.DiagramKind
	if kind == "" {
		kind = DiagramKindArchimate
	}
	var attrs strings.Builder
	fmt.Fprintf(&attrs, ` name="%s" id="%s"`, xmlAttrEscape(d.Name), xmlAttrEscape(d.ArchimateID))
	if kind == DiagramKindArchimate && d.Viewpoint != "" && d.Viewpoint != ViewpointNone {
		fmt.Fprintf(&attrs, ` viewpoint="%s"`, xmlAttrEscape(string(d.Viewpoint)))
	}
	if d.ConnectionRouterType != "" {
		fmt.Fprintf(&attrs, ` connectionRouterType="%s"`, xmlAttrEscape(d.ConnectionRouterType))
	}
	if d.Background != 0 {
		fmt.Fprintf(&attrs, ` background="%d"`, d.Background)
	}

	// Pre-index outgoing ConnectionShapes, incoming targetConnections IDs, and parent->children tree
	outgoingByShape := make(map[any][]*ConnectionShape)
	incomingIDsByShape := make(map[any][]string)
	for _, cs := range d.Connection_Shapes {
		if cs == nil {
			continue
		}
		src := cs.SourceRectShape()
		dst := cs.TargetRectShape()
		if src == nil || dst == nil {
			continue
		}
		outgoingByShape[src] = append(outgoingByShape[src], cs)
		incomingIDsByShape[dst] = append(incomingIDsByShape[dst], cs.ArchimateID)
	}

	childrenOf := make(map[any][]any)
	var topLevel []any
	for _, gs := range d.Group_Shapes {
		if gs == nil {
			continue
		}
		if gs.ParentGroupShape != nil {
			childrenOf[gs.ParentGroupShape] = append(childrenOf[gs.ParentGroupShape], gs)
		} else if gs.ParentElementShape != nil {
			childrenOf[gs.ParentElementShape] = append(childrenOf[gs.ParentElementShape], gs)
		} else {
			topLevel = append(topLevel, gs)
		}
	}
	for _, es := range d.Element_Shapes {
		if es == nil || es.Element == nil {
			continue
		}
		if es.ParentElementShape != nil {
			childrenOf[es.ParentElementShape] = append(childrenOf[es.ParentElementShape], es)
		} else if es.ParentGroupShape != nil {
			childrenOf[es.ParentGroupShape] = append(childrenOf[es.ParentGroupShape], es)
		} else {
			topLevel = append(topLevel, es)
		}
	}
	for _, ns := range d.Note_Shapes {
		if ns == nil {
			continue
		}
		if ns.ParentGroupShape != nil {
			childrenOf[ns.ParentGroupShape] = append(childrenOf[ns.ParentGroupShape], ns)
		} else if ns.ParentElementShape != nil {
			childrenOf[ns.ParentElementShape] = append(childrenOf[ns.ParentElementShape], ns)
		} else {
			topLevel = append(topLevel, ns)
		}
	}

	fmt.Fprintf(sb, `%s<element xsi:type="archimate:%s"%s>`+"\n", indent, xmlAttrEscape(string(kind)), attrs.String())

	var writeVisualChild func(item any, parentX, parentY float64, cIndent string)
	writeVisualChild = func(item any, parentX, parentY float64, cIndent string) {
		var r RectShapeInterface
		var childXSI string
		var extraAttrs strings.Builder
		var contentTag, docTag, notesTag string
		var props []*Property

		switch x := item.(type) {
		case *ElementShape:
			r = x
			childXSI = "archimate:DiagramObject"
			fmt.Fprintf(&extraAttrs, ` id="%s"`, xmlAttrEscape(x.ArchimateID))
			if inIDs := incomingIDsByShape[x]; len(inIDs) > 0 {
				fmt.Fprintf(&extraAttrs, ` targetConnections="%s"`, xmlAttrEscape(strings.Join(inIDs, " ")))
			}
			fmt.Fprintf(&extraAttrs, ` archimateElement="%s"`, xmlAttrEscape(x.Element.ArchimateID))
			if x.FigureType != 0 {
				fmt.Fprintf(&extraAttrs, ` type="%d"`, x.FigureType)
			}
			writeArchiRectStyleAttrs(&extraAttrs, x)
			props = x.Properties

		case *DiagramGroupShape:
			r = x
			childXSI = "archimate:Group"
			if kind == DiagramKindCanvas {
				childXSI = "archimate:CanvasModelBlock"
			}
			fmt.Fprintf(&extraAttrs, ` id="%s"`, xmlAttrEscape(x.ArchimateID))
			if x.Label != "" {
				fmt.Fprintf(&extraAttrs, ` name="%s"`, xmlAttrEscape(x.Label))
			}
			if inIDs := incomingIDsByShape[x]; len(inIDs) > 0 {
				fmt.Fprintf(&extraAttrs, ` targetConnections="%s"`, xmlAttrEscape(strings.Join(inIDs, " ")))
			}
			if x.BorderType != 0 {
				fmt.Fprintf(&extraAttrs, ` borderType="%d"`, x.BorderType)
			}
			if x.IsLocked {
				extraAttrs.WriteString(` locked="true"`)
			}
			writeArchiRectStyleAttrs(&extraAttrs, x)
			if kind == DiagramKindCanvas && strings.TrimSpace(x.Documentation) != "" {
				contentTag = x.Documentation
			} else {
				docTag = x.Documentation
			}
			props = x.Properties

		case *DiagramNoteShape:
			r = x
			switch x.VisualKind {
			case VisualKindDiagramRef:
				childXSI = "archimate:DiagramModelReference"
			case VisualKindSketchSticky:
				childXSI = "archimate:SketchModelSticky"
			case VisualKindSketchActor:
				childXSI = "archimate:SketchModelActor"
			case VisualKindCanvasSticky:
				childXSI = "archimate:CanvasModelSticky"
			case VisualKindCanvasImage:
				childXSI = "archimate:CanvasModelImage"
			default:
				childXSI = "archimate:Note"
			}
			fmt.Fprintf(&extraAttrs, ` id="%s"`, xmlAttrEscape(x.ArchimateID))
			if x.VisualKind == VisualKindSketchActor && x.Content != "" {
				fmt.Fprintf(&extraAttrs, ` name="%s"`, xmlAttrEscape(x.Content))
			}
			if inIDs := incomingIDsByShape[x]; len(inIDs) > 0 {
				fmt.Fprintf(&extraAttrs, ` targetConnections="%s"`, xmlAttrEscape(strings.Join(inIDs, " ")))
			}
			if x.VisualKind == VisualKindDiagramRef && x.ReferencedDiagram != nil {
				fmt.Fprintf(&extraAttrs, ` model="%s"`, xmlAttrEscape(x.ReferencedDiagram.ArchimateID))
			}
			if x.ImagePath != "" {
				fmt.Fprintf(&extraAttrs, ` imagePath="%s"`, xmlAttrEscape(x.ImagePath))
			}
			if x.BorderType != 0 {
				fmt.Fprintf(&extraAttrs, ` borderType="%d"`, x.BorderType)
			}
			if x.IsLocked {
				extraAttrs.WriteString(` locked="true"`)
			}
			writeArchiRectStyleAttrs(&extraAttrs, x)
			if x.VisualKind != VisualKindSketchActor && x.VisualKind != VisualKindDiagramRef {
				contentTag = x.Content
			}
			notesTag = x.Notes
			props = x.Properties
		}

		if r == nil {
			return
		}
		relX := int(math.Round(r.GetX() - parentX))
		relY := int(math.Round(r.GetY() - parentY))
		w := int(math.Round(r.GetWidth()))
		h := int(math.Round(r.GetHeight()))

		fmt.Fprintf(sb, `%s<child xsi:type="%s"%s>`+"\n", cIndent, childXSI, extraAttrs.String())
		inner := cIndent + "  "
		fmt.Fprintf(sb, `%s<bounds x="%d" y="%d" width="%d" height="%d"/>`+"\n", inner, relX, relY, w, h)

		for _, cs := range outgoingByShape[item] {
			writeArchiNativeSourceConnection(sb, cs, inner)
		}
		for _, nested := range childrenOf[item] {
			writeVisualChild(nested, r.GetX(), r.GetY(), inner)
		}
		if strings.TrimSpace(contentTag) != "" {
			fmt.Fprintf(sb, "%s<content>%s</content>\n", inner, html.EscapeString(contentTag))
		}
		if strings.TrimSpace(notesTag) != "" {
			fmt.Fprintf(sb, "%s<notes>%s</notes>\n", inner, html.EscapeString(notesTag))
		}
		if strings.TrimSpace(docTag) != "" {
			fmt.Fprintf(sb, "%s<documentation>%s</documentation>\n", inner, html.EscapeString(docTag))
		}
		writeArchiNativeProps(sb, props, inner)
		fmt.Fprintf(sb, "%s</child>\n", cIndent)
	}

	for _, top := range topLevel {
		writeVisualChild(top, 0, 0, indent+"  ")
	}
	if strings.TrimSpace(d.Documentation) != "" {
		fmt.Fprintf(sb, "%s  <documentation>%s</documentation>\n", indent, html.EscapeString(d.Documentation))
	}
	writeArchiNativeProps(sb, d.Properties, indent+"  ")
	fmt.Fprintf(sb, "%s</element>\n", indent)
}

func writeArchiNativeSourceConnection(sb *strings.Builder, cs *ConnectionShape, indent string) {
	src := cs.SourceRectShape()
	dst := cs.TargetRectShape()
	srcID := visualShapeID(src)
	dstID := visualShapeID(dst)
	if srcID == "" || dstID == "" {
		return
	}

	connXSI := "archimate:Connection"
	if cs.Relationship == nil {
		connXSI = "archimate:DiagramModelConnection"
	}

	var attrs strings.Builder
	fmt.Fprintf(&attrs, ` id="%s"`, xmlAttrEscape(cs.ArchimateID))
	if cs.Label != "" {
		fmt.Fprintf(&attrs, ` name="%s"`, xmlAttrEscape(cs.Label))
	}
	fmt.Fprintf(&attrs, ` source="%s" target="%s"`, xmlAttrEscape(srcID), xmlAttrEscape(dstID))
	if cs.Relationship != nil {
		fmt.Fprintf(&attrs, ` archimateRelationship="%s"`, xmlAttrEscape(cs.Relationship.ArchimateID))
	}
	if cs.LineStyle != 0 {
		fmt.Fprintf(&attrs, ` type="%d"`, cs.LineStyle)
	}
	if cs.GetIsPresentationOverridden() {
		if cs.GetStroke() != "" {
			fmt.Fprintf(&attrs, ` lineColor="%s"`, xmlAttrEscape(cs.GetStroke()))
		}
		if cs.GetStrokeWidth() > 0 {
			fmt.Fprintf(&attrs, ` lineWidth="%d"`, int(math.Round(cs.GetStrokeWidth())))
		}
		if cs.GetFontColor() != "" {
			fmt.Fprintf(&attrs, ` fontColor="%s"`, xmlAttrEscape(cs.GetFontColor()))
		}
	}

	hasBody := len(cs.ControlPointShapes) > 0 || strings.TrimSpace(cs.Documentation) != "" || len(cs.Properties) > 0
	if !hasBody {
		fmt.Fprintf(sb, `%s<sourceConnection xsi:type="%s"%s/>`+"\n", indent, connXSI, attrs.String())
		return
	}

	fmt.Fprintf(sb, `%s<sourceConnection xsi:type="%s"%s>`+"\n", indent, connXSI, attrs.String())
	scx := src.GetX() + src.GetWidth()/2.0
	scy := src.GetY() + src.GetHeight()/2.0
	tcx := dst.GetX() + dst.GetWidth()/2.0
	tcy := dst.GetY() + dst.GetHeight()/2.0
	for _, cp := range cs.ControlPointShapes {
		if cp == nil {
			continue
		}
		bx, by := cp.ResolvedAbsPoint(src, dst)
		startX := int(math.Round(bx - scx))
		startY := int(math.Round(by - scy))
		endX := int(math.Round(bx - tcx))
		endY := int(math.Round(by - tcy))
		fmt.Fprintf(sb, `%s  <bendpoint startX="%d" startY="%d" endX="%d" endY="%d"/>`+"\n",
			indent, startX, startY, endX, endY)
	}
	if strings.TrimSpace(cs.Documentation) != "" {
		fmt.Fprintf(sb, "%s  <documentation>%s</documentation>\n", indent, html.EscapeString(cs.Documentation))
	}
	writeArchiNativeProps(sb, cs.Properties, indent+"  ")
	fmt.Fprintf(sb, "%s</sourceConnection>\n", indent)
}

func writeArchiRectStyleAttrs(attrs *strings.Builder, r RectShapeInterface) {
	if !r.GetIsPresentationOverridden() {
		return
	}
	if r.GetColor() != "" {
		fmt.Fprintf(attrs, ` fillColor="%s"`, xmlAttrEscape(r.GetColor()))
	}
	if r.GetStroke() != "" {
		fmt.Fprintf(attrs, ` lineColor="%s"`, xmlAttrEscape(r.GetStroke()))
	}
	if r.GetFontColor() != "" {
		fmt.Fprintf(attrs, ` fontColor="%s"`, xmlAttrEscape(r.GetFontColor()))
	}
	if r.GetStrokeWidth() > 0 {
		fmt.Fprintf(attrs, ` lineWidth="%d"`, int(math.Round(r.GetStrokeWidth())))
	}
}

func writeArchiNativeProps(sb *strings.Builder, props []*Property, indent string) {
	for _, p := range props {
		if p != nil && p.Name != "" {
			fmt.Fprintf(sb, `%s<property key="%s" value="%s"/>`+"\n",
				indent, xmlAttrEscape(p.Name), xmlAttrEscape(p.Value))
		}
	}
}

func xmlAttrEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

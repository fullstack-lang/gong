package models

import (
	"encoding/xml"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// --- The Open Group ArchiMate 3.x Model Exchange Format (.xml) Importer & Exporter ---

const openExchangeNS = "http://www.opengroup.org/xsd/archimate/3.0/"

type openExchangeLangText struct {
	Lang  string `xml:"lang,attr"`
	Value string `xml:",chardata"`
}

func firstLangText(items []openExchangeLangText) string {
	for _, it := range items {
		if strings.EqualFold(it.Lang, "en") && strings.TrimSpace(it.Value) != "" {
			return strings.TrimSpace(it.Value)
		}
	}
	for _, it := range items {
		if strings.TrimSpace(it.Value) != "" {
			return strings.TrimSpace(it.Value)
		}
	}
	return ""
}

type openExchangeModelXML struct {
	Identifier   string                 `xml:"identifier,attr"`
	Version      string                 `xml:"version,attr"`
	Names        []openExchangeLangText `xml:"name"`
	Docs         []openExchangeLangText `xml:"documentation"`
	Properties   []openExchangePropXML  `xml:"properties>property"`
	Elements     []openExchangeElemXML  `xml:"elements>element"`
	Relations    []openExchangeRelXML   `xml:"relationships>relationship"`
	OrgItems     []openExchangeItemXML  `xml:"organizations>item"`
	PropDefs     []openExchangePropDef  `xml:"propertyDefinitions>propertyDefinition"`
	DiagramViews []openExchangeViewXML  `xml:"views>diagrams>view"`
}

type openExchangePropDef struct {
	Identifier string                 `xml:"identifier,attr"`
	Type       string                 `xml:"type,attr"`
	Names      []openExchangeLangText `xml:"name"`
}

type openExchangePropXML struct {
	DefRef string                 `xml:"propertyDefinitionRef,attr"`
	Values []openExchangeLangText `xml:"value"`
}

type openExchangeElemXML struct {
	Identifier string                 `xml:"identifier,attr"`
	XSIType    string                 `xml:"type,attr"`
	Names      []openExchangeLangText `xml:"name"`
	Docs       []openExchangeLangText `xml:"documentation"`
	Properties []openExchangePropXML  `xml:"properties>property"`
}

type openExchangeRelXML struct {
	Identifier string                 `xml:"identifier,attr"`
	XSIType    string                 `xml:"type,attr"`
	Source     string                 `xml:"source,attr"`
	Target     string                 `xml:"target,attr"`
	AccessType string                 `xml:"accessType,attr"`
	Modifier   string                 `xml:"modifier,attr"`
	IsDirected string                 `xml:"isDirected,attr"`
	Names      []openExchangeLangText `xml:"name"`
	Docs       []openExchangeLangText `xml:"documentation"`
	Properties []openExchangePropXML  `xml:"properties>property"`
}

type openExchangeItemXML struct {
	IdentifierRef string                 `xml:"identifierRef,attr"`
	Labels        []openExchangeLangText `xml:"label"`
	Docs          []openExchangeLangText `xml:"documentation"`
	Items         []openExchangeItemXML  `xml:"item"`
}

type openExchangeRGBA struct {
	R int  `xml:"r,attr"`
	G int  `xml:"g,attr"`
	B int  `xml:"b,attr"`
	A *int `xml:"a,attr"`
}

type openExchangeFontXML struct {
	Name  string            `xml:"name,attr"`
	Size  float64           `xml:"size,attr"`
	Color *openExchangeRGBA `xml:"color"`
}

type openExchangeStyleXML struct {
	LineWidth float64              `xml:"lineWidth,attr"`
	FillColor *openExchangeRGBA    `xml:"fillColor"`
	LineColor *openExchangeRGBA    `xml:"lineColor"`
	Font      *openExchangeFontXML `xml:"font"`
}

type openExchangeNodeXML struct {
	Identifier  string                 `xml:"identifier,attr"`
	ElementRef  string                 `xml:"elementRef,attr"`
	ViewRef     string                 `xml:"viewRef,attr"`
	XSIType     string                 `xml:"type,attr"`
	X           float64                `xml:"x,attr"`
	Y           float64                `xml:"y,attr"`
	W           float64                `xml:"w,attr"`
	H           float64                `xml:"h,attr"`
	Labels      []openExchangeLangText `xml:"label"`
	Docs        []openExchangeLangText `xml:"documentation"`
	Style       *openExchangeStyleXML  `xml:"style"`
	Nodes       []openExchangeNodeXML  `xml:"node"`
	Connections []openExchangeConnXML  `xml:"connection"`
	Properties  []openExchangePropXML  `xml:"properties>property"`
}

type openExchangeBendpointXML struct {
	X float64 `xml:"x,attr"`
	Y float64 `xml:"y,attr"`
}

type openExchangeConnXML struct {
	Identifier      string                     `xml:"identifier,attr"`
	RelationshipRef string                     `xml:"relationshipRef,attr"`
	XSIType         string                     `xml:"type,attr"`
	Source          string                     `xml:"source,attr"`
	Target          string                     `xml:"target,attr"`
	Labels          []openExchangeLangText     `xml:"label"`
	Docs            []openExchangeLangText     `xml:"documentation"`
	Style           *openExchangeStyleXML      `xml:"style"`
	Bendpoints      []openExchangeBendpointXML `xml:"bendpoint"`
	Properties      []openExchangePropXML      `xml:"properties>property"`
}

type openExchangeViewXML struct {
	Identifier  string                 `xml:"identifier,attr"`
	XSIType     string                 `xml:"type,attr"`
	Viewpoint   string                 `xml:"viewpoint,attr"`
	Names       []openExchangeLangText `xml:"name"`
	Docs        []openExchangeLangText `xml:"documentation"`
	Nodes       []openExchangeNodeXML  `xml:"node"`
	Connections []openExchangeConnXML  `xml:"connection"`
	Properties  []openExchangePropXML  `xml:"properties>property"`
}

func rgbaToHex(c *openExchangeRGBA) string {
	if c == nil {
		return ""
	}
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return v
	}
	return fmt.Sprintf("#%02X%02X%02X", clamp(c.R), clamp(c.G), clamp(c.B))
}

func hexToRGBA(hex string) (int, int, int, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	r, err1 := strconv.ParseInt(s[0:2], 16, 32)
	g, err2 := strconv.ParseInt(s[2:4], 16, 32)
	b, err3 := strconv.ParseInt(s[4:6], 16, 32)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return int(r), int(g), int(b), true
}

func parseOpenExchangeXMLIntoStage(stage *Stage, data []byte) error {
	var doc openExchangeModelXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("failed unmarshalling Open Group ArchiMate Exchange XML: %w", err)
	}

	propDefNames := make(map[string]string)
	for _, pd := range doc.PropDefs {
		name := firstLangText(pd.Names)
		if name == "" {
			name = pd.Identifier
		}
		propDefNames[pd.Identifier] = name
	}

	stageExchangeProps := func(root *Library, raw []openExchangePropXML) []*Property {
		if len(raw) == 0 {
			return nil
		}
		out := make([]*Property, 0, len(raw))
		for _, rp := range raw {
			key := propDefNames[rp.DefRef]
			if key == "" {
				key = rp.DefRef
			}
			p := (&Property{
				Name:  key,
				Value: firstLangText(rp.Values),
			}).Stage(stage)
			p.SetOwningLibrary(root)
			out = append(out, p)
		}
		return out
	}

	modelName := firstLangText(doc.Names)
	if modelName == "" {
		modelName = "ArchiMate Exchange Model"
	}
	modelID := strings.TrimSpace(doc.Identifier)
	if modelID == "" {
		modelID = "id-model-exchange"
	}

	root := (&Library{
		Name:                   modelName,
		ArchimateID:            modelID,
		Version:                firstNonEmpty(doc.Version, "3.2"),
		Purpose:                firstLangText(doc.Docs),
		IsRootLibrary:          true,
		IsExpanded:             true,
		IsDiagramsNodeExpanded: true,
		NbPixPerCharacter:      7.6,
	}).Stage(stage)
	root.Properties = stageExchangeProps(root, doc.Properties)

	elemByID := make(map[string]*ArchimateElement)
	for _, re := range doc.Elements {
		et, jt, ok := ParseElementTypeAlias(re.XSIType)
		if !ok {
			et = ElementApplicationComponent
		}
		el := (&ArchimateElement{
			Name:          firstLangText(re.Names),
			ArchimateID:   re.Identifier,
			Layer:         LayerForElementType(et),
			ElementType:   et,
			JunctionType:  jt,
			Documentation: firstLangText(re.Docs),
		}).Stage(stage)
		el.SetOwningLibrary(root)
		el.Properties = stageExchangeProps(root, re.Properties)
		root.Elements = append(root.Elements, el)
		if re.Identifier != "" {
			elemByID[re.Identifier] = el
		}
	}

	relByID := make(map[string]*Relationship)
	type pendingExchangeRel struct {
		rel *Relationship
		src string
		dst string
	}
	var pendingRels []pendingExchangeRel
	for _, rr := range doc.Relations {
		rt, ok := ParseRelationshipTypeAlias(rr.XSIType)
		if !ok {
			rt = RelAssociation
		}
		acc := AccessWrite
		switch strings.TrimSpace(rr.AccessType) {
		case "Read", "read":
			acc = AccessRead
		case "Access", "access":
			acc = AccessAccess
		case "ReadWrite", "readWrite":
			acc = AccessReadWrite
		}
		rel := (&Relationship{
			Name:              firstLangText(rr.Names),
			ArchimateID:       rr.Identifier,
			RelationshipType:  rt,
			AccessType:        acc,
			InfluenceStrength: rr.Modifier,
			IsDirected:        strings.EqualFold(rr.IsDirected, "true") || rr.IsDirected == "1",
			Documentation:     firstLangText(rr.Docs),
		}).Stage(stage)
		rel.SetOwningLibrary(root)
		rel.Properties = stageExchangeProps(root, rr.Properties)
		root.Relationships = append(root.Relationships, rel)
		if rr.Identifier != "" {
			relByID[rr.Identifier] = rel
		}
		pendingRels = append(pendingRels, pendingExchangeRel{rel: rel, src: rr.Source, dst: rr.Target})
	}
	for _, pr := range pendingRels {
		if el, ok := elemByID[pr.src]; ok {
			pr.rel.Source = el
		} else if r, ok := relByID[pr.src]; ok {
			pr.rel.SourceRelationship = r
		}
		if el, ok := elemByID[pr.dst]; ok {
			pr.rel.Target = el
		} else if r, ok := relByID[pr.dst]; ok {
			pr.rel.TargetRelationship = r
		}
	}

	// Pre-create Diagrams so viewRef references resolve in any order
	diagByID := make(map[string]*Diagram)
	for i, rv := range doc.DiagramViews {
		dName := firstLangText(rv.Names)
		if dName == "" {
			dName = fmt.Sprintf("View %d", i+1)
		}
		diag := (&Diagram{
			Name:             dName,
			ArchimateID:      rv.Identifier,
			DiagramKind:      DiagramKindArchimate,
			Viewpoint:        ParseViewpointAlias(rv.Viewpoint),
			Documentation:    firstLangText(rv.Docs),
			IsChecked:        i == 0,
			IsEditable_:      true,
			Width:            1400,
			Height:           900,
			DefaultBoxWidth:  140,
			DefaultBoxHeigth: 60,
		}).Stage(stage)
		diag.SetOwningLibrary(root)
		diag.Properties = stageExchangeProps(root, rv.Properties)
		root.Diagrams = append(root.Diagrams, diag)
		if rv.Identifier != "" {
			diagByID[rv.Identifier] = diag
		}
	}

	// Populate visual nodes & connections for each Open Exchange view (coordinates in Open Exchange are absolute)
	for _, rv := range doc.DiagramViews {
		diag := diagByID[rv.Identifier]
		if diag == nil {
			continue
		}
		visualByID := make(map[string]any)
		var allConns []openExchangeConnXML
		allConns = append(allConns, rv.Connections...)

		var walkNode func(rn openExchangeNodeXML, parentShape any)
		walkNode = func(rn openExchangeNodeXML, parentShape any) {
			shortT := rn.XSIType
			if idx := strings.LastIndex(shortT, ":"); idx != -1 {
				shortT = shortT[idx+1:]
			}

			w := rn.W
			h := rn.H
			var created any

			switch {
			case rn.ElementRef != "" && elemByID[rn.ElementRef] != nil:
				el := elemByID[rn.ElementRef]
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
					Name:        el.Name + "-" + diag.Name,
					ArchimateID: rn.Identifier,
					Element:     el,
				}).Stage(stage)
				es.SetReceiver(es)
				es.SetX(rn.X)
				es.SetY(rn.Y)
				es.SetWidth(w)
				es.SetHeight(h)
				es.Properties = stageExchangeProps(root, rn.Properties)
				applyExchangeRectStyle(es, rn.Style)
				if pes, ok := parentShape.(*ElementShape); ok {
					es.ParentElementShape = pes
				} else if pgs, ok := parentShape.(*DiagramGroupShape); ok {
					es.ParentGroupShape = pgs
				}
				diag.Element_Shapes = append(diag.Element_Shapes, es)
				created = es

			case strings.EqualFold(shortT, "Container") || (rn.ElementRef == "" && rn.ViewRef == "" && len(rn.Nodes) > 0):
				if w <= 0 {
					w = 360
				}
				if h <= 0 {
					h = 200
				}
				lbl := firstLangText(rn.Labels)
				gs := (&DiagramGroupShape{
					Name:          firstNonEmpty(lbl, "Group") + "-" + diag.Name,
					ArchimateID:   rn.Identifier,
					Label:         lbl,
					Documentation: firstLangText(rn.Docs),
				}).Stage(stage)
				gs.SetReceiver(gs)
				gs.SetX(rn.X)
				gs.SetY(rn.Y)
				gs.SetWidth(w)
				gs.SetHeight(h)
				gs.Properties = stageExchangeProps(root, rn.Properties)
				applyExchangeRectStyle(gs, rn.Style)
				if pgs, ok := parentShape.(*DiagramGroupShape); ok {
					gs.ParentGroupShape = pgs
				} else if pes, ok := parentShape.(*ElementShape); ok {
					gs.ParentElementShape = pes
				}
				diag.Group_Shapes = append(diag.Group_Shapes, gs)
				created = gs

			default:
				vk := VisualKindNote
				var refDiag *Diagram
				if rn.ViewRef != "" {
					vk = VisualKindDiagramRef
					refDiag = diagByID[rn.ViewRef]
				}
				if w <= 0 {
					w = 180
				}
				if h <= 0 {
					h = 80
				}
				lbl := firstLangText(rn.Labels)
				if lbl == "" && refDiag != nil {
					lbl = refDiag.Name
				}
				ns := (&DiagramNoteShape{
					Name:              fmt.Sprintf("%s-%s-%d", vk, diag.Name, len(diag.Note_Shapes)+1),
					ArchimateID:       rn.Identifier,
					VisualKind:        vk,
					Content:           lbl,
					Notes:             firstLangText(rn.Docs),
					ReferencedDiagram: refDiag,
				}).Stage(stage)
				ns.SetReceiver(ns)
				ns.SetX(rn.X)
				ns.SetY(rn.Y)
				ns.SetWidth(w)
				ns.SetHeight(h)
				ns.Properties = stageExchangeProps(root, rn.Properties)
				applyExchangeRectStyle(ns, rn.Style)
				if pgs, ok := parentShape.(*DiagramGroupShape); ok {
					ns.ParentGroupShape = pgs
				} else if pes, ok := parentShape.(*ElementShape); ok {
					ns.ParentElementShape = pes
				}
				diag.Note_Shapes = append(diag.Note_Shapes, ns)
				created = ns
			}

			if rn.Identifier != "" && created != nil {
				visualByID[rn.Identifier] = created
			}
			allConns = append(allConns, rn.Connections...)
			nextParent := created
			if nextParent == nil {
				nextParent = parentShape
			}
			for _, sub := range rn.Nodes {
				walkNode(sub, nextParent)
			}
		}

		for _, topNode := range rv.Nodes {
			walkNode(topNode, nil)
		}

		for cIdx, rc := range allConns {
			srcVis := visualByID[rc.Source]
			dstVis := visualByID[rc.Target]
			if srcVis == nil || dstVis == nil {
				continue
			}
			var rel *Relationship
			if rc.RelationshipRef != "" {
				rel = relByID[rc.RelationshipRef]
			}
			lbl := firstLangText(rc.Labels)
			cs := (&ConnectionShape{
				Name:          firstNonEmpty(lbl, fmt.Sprintf("Conn-%s-%d", diag.Name, cIdx+1)),
				ArchimateID:   rc.Identifier,
				Label:         lbl,
				Documentation: firstLangText(rc.Docs),
				Relationship:  rel,
			}).Stage(stage)
			cs.Properties = stageExchangeProps(root, rc.Properties)
			applyExchangeLinkStyle(cs, rc.Style)
			bindConnectionEndpoint(cs, srcVis, true)
			bindConnectionEndpoint(cs, dstVis, false)

			srcRect := cs.SourceRectShape()
			dstRect := cs.TargetRectShape()
			for bIdx, bp := range rc.Bendpoints {
				cps := (&ControlPointShape{
					Name:         fmt.Sprintf("bp-%s-%d", cs.ArchimateID, bIdx+1),
					AbsX:         bp.X,
					AbsY:         bp.Y,
					HasAbsCoords: true,
				}).Stage(stage)
				cps.SyncRelativeFromAbs(srcRect, dstRect)
				cs.ControlPointShapes = append(cs.ControlPointShapes, cps)
			}
			diag.Connection_Shapes = append(diag.Connection_Shapes, cs)
		}
	}

	// Reconstruct Folder tree from <organizations> when present
	if len(doc.OrgItems) > 0 {
		var buildOrgFolder func(it openExchangeItemXML, idx int) *Folder
		buildOrgFolder = func(it openExchangeItemXML, idx int) *Folder {
			if it.IdentifierRef != "" {
				return nil
			}
			lbl := firstLangText(it.Labels)
			ft := inferFolderTypeFromLabel(lbl)
			if lbl == "" {
				lbl = fmt.Sprintf("Folder %d", idx+1)
			}
			f := (&Folder{
				Name:          lbl,
				ArchimateID:   deterministicArchimateID("org", idx+1, lbl),
				FolderType:    ft,
				Documentation: firstLangText(it.Docs),
			}).Stage(stage)
			f.SetOwningLibrary(root)

			for sIdx, child := range it.Items {
				if child.IdentifierRef != "" {
					if el, ok := elemByID[child.IdentifierRef]; ok {
						f.Elements = append(f.Elements, el)
					} else if rel, ok := relByID[child.IdentifierRef]; ok {
						f.Relationships = append(f.Relationships, rel)
					} else if d, ok := diagByID[child.IdentifierRef]; ok {
						f.Diagrams = append(f.Diagrams, d)
					}
					continue
				}
				if sf := buildOrgFolder(child, idx*100+sIdx+1); sf != nil {
					f.SubFolders = append(f.SubFolders, sf)
				}
			}
			return f
		}
		for i, top := range doc.OrgItems {
			if f := buildOrgFolder(top, i); f != nil {
				root.Folders = append(root.Folders, f)
			}
		}
	}

	return nil
}

func inferFolderTypeFromLabel(label string) FolderType {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "strategy":
		return FolderStrategy
	case "business":
		return FolderBusiness
	case "application":
		return FolderApplication
	case "technology", "technology & physical", "technology and physical", "physical":
		return FolderTechnology
	case "motivation":
		return FolderMotivation
	case "implementation & migration", "implementation and migration":
		return FolderImplementationMigration
	case "other", "connectors":
		return FolderOther
	case "relations", "relationships":
		return FolderRelations
	case "views", "diagrams":
		return FolderDiagrams
	default:
		return FolderUser
	}
}

func applyExchangeRectStyle(r RectShapeInterface, st *openExchangeStyleXML) {
	if st == nil {
		return
	}
	fill := rgbaToHex(st.FillColor)
	line := rgbaToHex(st.LineColor)
	font := ""
	if st.Font != nil {
		font = rgbaToHex(st.Font.Color)
	}
	if fill == "" && line == "" && font == "" && st.LineWidth <= 0 {
		return
	}
	r.SetIsPresentationOverridden(true)
	if fill != "" {
		r.SetColor(fill)
	}
	if st.FillColor != nil && st.FillColor.A != nil {
		r.SetFillOpacity(math.Min(1.0, math.Max(0.05, float64(*st.FillColor.A)/100.0)))
	} else {
		r.SetFillOpacity(0.95)
	}
	if line != "" {
		r.SetStroke(line)
	}
	if st.LineWidth > 0 {
		r.SetStrokeWidth(st.LineWidth)
	} else {
		r.SetStrokeWidth(1.3)
	}
	r.SetStrokeOpacity(1.0)
	if font != "" {
		r.SetFontColor(font)
	}
}

func applyExchangeLinkStyle(l LinkShapeInterface, st *openExchangeStyleXML) {
	if st == nil {
		return
	}
	line := rgbaToHex(st.LineColor)
	font := ""
	if st.Font != nil {
		font = rgbaToHex(st.Font.Color)
	}
	if line == "" && font == "" && st.LineWidth <= 0 {
		return
	}
	l.SetIsPresentationOverridden(true)
	if line != "" {
		l.SetStroke(line)
	}
	if st.LineWidth > 0 {
		l.SetStrokeWidth(st.LineWidth)
	} else {
		l.SetStrokeWidth(1.4)
	}
	l.SetStrokeOpacity(1.0)
	if font != "" {
		l.SetFontColor(font)
	}
}

// MarshalOpenExchangeXML serializes stage into an Open Group ArchiMate 3.x Model Exchange XML document.
func MarshalOpenExchangeXML(stage *Stage) ([]byte, error) {
	ensureAllIDsForExport(stage)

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
	version := "3.2"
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

	// Collect unique property definition keys across the entire stage
	propDefIDByKey := make(map[string]string)
	var orderedPropKeys []string
	registerProps := func(props []*Property) {
		for _, p := range props {
			if p != nil && p.Name != "" {
				if _, exists := propDefIDByKey[p.Name]; !exists {
					id := fmt.Sprintf("propid-%d", len(orderedPropKeys)+1)
					propDefIDByKey[p.Name] = id
					orderedPropKeys = append(orderedPropKeys, p.Name)
				}
			}
		}
	}
	registerProps(modelProps)
	elements := stage.GetInstancesByOrder[*ArchimateElement]()
	for _, el := range elements {
		registerProps(el.Properties)
	}
	relationships := stage.GetInstancesByOrder[*Relationship]()
	for _, rel := range relationships {
		registerProps(rel.Properties)
	}
	diagrams := stage.GetInstancesByOrder[*Diagram]()
	for _, d := range diagrams {
		registerProps(d.Properties)
		for _, es := range d.Element_Shapes {
			if es != nil {
				registerProps(es.Properties)
			}
		}
		for _, gs := range d.Group_Shapes {
			if gs != nil {
				registerProps(gs.Properties)
			}
		}
		for _, ns := range d.Note_Shapes {
			if ns != nil {
				registerProps(ns.Properties)
			}
		}
		for _, cs := range d.Connection_Shapes {
			if cs != nil {
				registerProps(cs.Properties)
			}
		}
	}

	writeExchangeProps := func(sb *strings.Builder, props []*Property, indent string) {
		var valid []*Property
		for _, p := range props {
			if p != nil && p.Name != "" {
				valid = append(valid, p)
			}
		}
		if len(valid) == 0 {
			return
		}
		fmt.Fprintf(sb, "%s<properties>\n", indent)
		for _, p := range valid {
			fmt.Fprintf(sb, `%s  <property propertyDefinitionRef="%s">`+"\n", indent, xmlAttrEscape(propDefIDByKey[p.Name]))
			fmt.Fprintf(sb, `%s    <value xml:lang="en">%s</value>`+"\n", indent, html.EscapeString(p.Value))
			fmt.Fprintf(sb, "%s  </property>\n", indent)
		}
		fmt.Fprintf(sb, "%s</properties>\n", indent)
	}

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&sb, `<model xmlns="%s" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="%s http://www.opengroup.org/xsd/archimate/3.1/archimate3_Diagram.xsd" identifier="%s" version="%s">`+"\n",
		openExchangeNS, openExchangeNS, xmlAttrEscape(modelID), xmlAttrEscape(version))
	fmt.Fprintf(&sb, `  <name xml:lang="en">%s</name>`+"\n", html.EscapeString(modelName))
	if strings.TrimSpace(purpose) != "" {
		fmt.Fprintf(&sb, `  <documentation xml:lang="en">%s</documentation>`+"\n", html.EscapeString(purpose))
	}
	writeExchangeProps(&sb, modelProps, "  ")

	// 1. <elements>
	if len(elements) > 0 {
		sb.WriteString("  <elements>\n")
		for _, el := range elements {
			xsiT := string(el.ElementType)
			if el.ElementType == ElementJunction {
				if el.JunctionType == JunctionOr {
					xsiT = "OrJunction"
				} else {
					xsiT = "AndJunction"
				}
			}
			fmt.Fprintf(&sb, `    <element identifier="%s" xsi:type="%s">`+"\n",
				xmlAttrEscape(el.ArchimateID), xmlAttrEscape(xsiT))
			elName := el.Name
			if elName == "" {
				elName = xsiT
			}
			fmt.Fprintf(&sb, `      <name xml:lang="en">%s</name>`+"\n", html.EscapeString(elName))
			if strings.TrimSpace(el.Documentation) != "" {
				fmt.Fprintf(&sb, `      <documentation xml:lang="en">%s</documentation>`+"\n", html.EscapeString(el.Documentation))
			}
			writeExchangeProps(&sb, el.Properties, "      ")
			sb.WriteString("    </element>\n")
		}
		sb.WriteString("  </elements>\n")
	}

	// 2. <relationships>
	if len(relationships) > 0 {
		sb.WriteString("  <relationships>\n")
		for _, rel := range relationships {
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
				continue
			}
			var extra strings.Builder
			if rel.RelationshipType == RelAccess && rel.AccessType != "" {
				fmt.Fprintf(&extra, ` accessType="%s"`, xmlAttrEscape(string(rel.AccessType)))
			}
			if rel.RelationshipType == RelInfluence && rel.InfluenceStrength != "" {
				fmt.Fprintf(&extra, ` modifier="%s"`, xmlAttrEscape(rel.InfluenceStrength))
			}
			if rel.RelationshipType == RelAssociation && rel.IsDirected {
				extra.WriteString(` isDirected="true"`)
			}
			fmt.Fprintf(&sb, `    <relationship identifier="%s" source="%s" target="%s" xsi:type="%s"%s>`+"\n",
				xmlAttrEscape(rel.ArchimateID), xmlAttrEscape(srcID), xmlAttrEscape(dstID),
				xmlAttrEscape(string(rel.RelationshipType)), extra.String())
			if rel.Name != "" {
				fmt.Fprintf(&sb, `      <name xml:lang="en">%s</name>`+"\n", html.EscapeString(rel.Name))
			}
			if strings.TrimSpace(rel.Documentation) != "" {
				fmt.Fprintf(&sb, `      <documentation xml:lang="en">%s</documentation>`+"\n", html.EscapeString(rel.Documentation))
			}
			writeExchangeProps(&sb, rel.Properties, "      ")
			sb.WriteString("    </relationship>\n")
		}
		sb.WriteString("  </relationships>\n")
	}

	// 3. <organizations>
	if len(topFolders) > 0 {
		sb.WriteString("  <organizations>\n")
		var writeOrgItem func(f *Folder, indent string)
		writeOrgItem = func(f *Folder, indent string) {
			if f == nil {
				return
			}
			if len(f.SubFolders) == 0 && len(f.Elements) == 0 && len(f.Relationships) == 0 && len(f.Diagrams) == 0 {
				return
			}
			fmt.Fprintf(&sb, "%s<item>\n", indent)
			fmt.Fprintf(&sb, `%s  <label xml:lang="en">%s</label>`+"\n", indent, html.EscapeString(f.Name))
			if strings.TrimSpace(f.Documentation) != "" {
				fmt.Fprintf(&sb, `%s  <documentation xml:lang="en">%s</documentation>`+"\n", indent, html.EscapeString(f.Documentation))
			}
			for _, sf := range f.SubFolders {
				writeOrgItem(sf, indent+"  ")
			}
			for _, el := range f.Elements {
				if el != nil {
					fmt.Fprintf(&sb, `%s  <item identifierRef="%s"/>`+"\n", indent, xmlAttrEscape(el.ArchimateID))
				}
			}
			for _, rel := range f.Relationships {
				if rel != nil {
					fmt.Fprintf(&sb, `%s  <item identifierRef="%s"/>`+"\n", indent, xmlAttrEscape(rel.ArchimateID))
				}
			}
			for _, d := range f.Diagrams {
				if d != nil {
					fmt.Fprintf(&sb, `%s  <item identifierRef="%s"/>`+"\n", indent, xmlAttrEscape(d.ArchimateID))
				}
			}
			fmt.Fprintf(&sb, "%s</item>\n", indent)
		}
		for _, f := range topFolders {
			writeOrgItem(f, "    ")
		}
		sb.WriteString("  </organizations>\n")
	}

	// 4. <propertyDefinitions>
	if len(orderedPropKeys) > 0 {
		sb.WriteString("  <propertyDefinitions>\n")
		for _, key := range orderedPropKeys {
			fmt.Fprintf(&sb, `    <propertyDefinition identifier="%s" type="string">`+"\n", xmlAttrEscape(propDefIDByKey[key]))
			fmt.Fprintf(&sb, `      <name xml:lang="en">%s</name>`+"\n", html.EscapeString(key))
			sb.WriteString("    </propertyDefinition>\n")
		}
		sb.WriteString("  </propertyDefinitions>\n")
	}

	// 5. <views><diagrams>
	if len(diagrams) > 0 {
		sb.WriteString("  <views>\n    <diagrams>\n")
		for _, d := range diagrams {
			vpAttr := ""
			if d.Viewpoint != "" && d.Viewpoint != ViewpointNone {
				vpAttr = fmt.Sprintf(` viewpoint="%s"`, xmlAttrEscape(ViewpointLabel(d.Viewpoint)))
			}
			fmt.Fprintf(&sb, `      <view identifier="%s" xsi:type="Diagram"%s>`+"\n",
				xmlAttrEscape(d.ArchimateID), vpAttr)
			fmt.Fprintf(&sb, `        <name xml:lang="en">%s</name>`+"\n", html.EscapeString(d.Name))
			if strings.TrimSpace(d.Documentation) != "" {
				fmt.Fprintf(&sb, `        <documentation xml:lang="en">%s</documentation>`+"\n", html.EscapeString(d.Documentation))
			}
			writeExchangeProps(&sb, d.Properties, "        ")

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

			var writeExchangeNode func(item any, nIndent string)
			writeExchangeNode = func(item any, nIndent string) {
				switch x := item.(type) {
				case *ElementShape:
					fmt.Fprintf(&sb, `%s<node identifier="%s" elementRef="%s" xsi:type="Element" x="%d" y="%d" w="%d" h="%d">`+"\n",
						nIndent, xmlAttrEscape(x.ArchimateID), xmlAttrEscape(x.Element.ArchimateID),
						int(math.Round(x.GetX())), int(math.Round(x.GetY())),
						int(math.Round(x.GetWidth())), int(math.Round(x.GetHeight())))
					writeExchangeRectStyle(&sb, x, nIndent+"  ")
					writeExchangeProps(&sb, x.Properties, nIndent+"  ")
					for _, sub := range childrenOf[item] {
						writeExchangeNode(sub, nIndent+"  ")
					}
					fmt.Fprintf(&sb, "%s</node>\n", nIndent)

				case *DiagramGroupShape:
					fmt.Fprintf(&sb, `%s<node identifier="%s" xsi:type="Container" x="%d" y="%d" w="%d" h="%d">`+"\n",
						nIndent, xmlAttrEscape(x.ArchimateID),
						int(math.Round(x.GetX())), int(math.Round(x.GetY())),
						int(math.Round(x.GetWidth())), int(math.Round(x.GetHeight())))
					if x.Label != "" {
						fmt.Fprintf(&sb, `%s  <label xml:lang="en">%s</label>`+"\n", nIndent, html.EscapeString(x.Label))
					}
					if strings.TrimSpace(x.Documentation) != "" {
						fmt.Fprintf(&sb, `%s  <documentation xml:lang="en">%s</documentation>`+"\n", nIndent, html.EscapeString(x.Documentation))
					}
					writeExchangeRectStyle(&sb, x, nIndent+"  ")
					writeExchangeProps(&sb, x.Properties, nIndent+"  ")
					for _, sub := range childrenOf[item] {
						writeExchangeNode(sub, nIndent+"  ")
					}
					fmt.Fprintf(&sb, "%s</node>\n", nIndent)

				case *DiagramNoteShape:
					viewRefAttr := ""
					if x.VisualKind == VisualKindDiagramRef && x.ReferencedDiagram != nil {
						viewRefAttr = fmt.Sprintf(` viewRef="%s"`, xmlAttrEscape(x.ReferencedDiagram.ArchimateID))
					}
					fmt.Fprintf(&sb, `%s<node identifier="%s"%s xsi:type="Label" x="%d" y="%d" w="%d" h="%d">`+"\n",
						nIndent, xmlAttrEscape(x.ArchimateID), viewRefAttr,
						int(math.Round(x.GetX())), int(math.Round(x.GetY())),
						int(math.Round(x.GetWidth())), int(math.Round(x.GetHeight())))
					lbl := x.Content
					if lbl == "" && x.ReferencedDiagram != nil {
						lbl = x.ReferencedDiagram.Name
					}
					if lbl != "" {
						fmt.Fprintf(&sb, `%s  <label xml:lang="en">%s</label>`+"\n", nIndent, html.EscapeString(lbl))
					}
					writeExchangeRectStyle(&sb, x, nIndent+"  ")
					writeExchangeProps(&sb, x.Properties, nIndent+"  ")
					fmt.Fprintf(&sb, "%s</node>\n", nIndent)
				}
			}

			for _, top := range topLevel {
				writeExchangeNode(top, "        ")
			}

			for _, cs := range d.Connection_Shapes {
				if cs == nil {
					continue
				}
				src := cs.SourceRectShape()
				dst := cs.TargetRectShape()
				srcID := visualShapeID(src)
				dstID := visualShapeID(dst)
				if srcID == "" || dstID == "" {
					continue
				}
				connXSI := "Line"
				relRefAttr := ""
				if cs.Relationship != nil {
					connXSI = "Relationship"
					relRefAttr = fmt.Sprintf(` relationshipRef="%s"`, xmlAttrEscape(cs.Relationship.ArchimateID))
				}
				fmt.Fprintf(&sb, `        <connection identifier="%s"%s xsi:type="%s" source="%s" target="%s">`+"\n",
					xmlAttrEscape(cs.ArchimateID), relRefAttr, connXSI,
					xmlAttrEscape(srcID), xmlAttrEscape(dstID))
				if cs.Label != "" {
					fmt.Fprintf(&sb, `          <label xml:lang="en">%s</label>`+"\n", html.EscapeString(cs.Label))
				}
				writeExchangeLinkStyle(&sb, cs, "          ")
				for _, cp := range cs.ControlPointShapes {
					if cp == nil {
						continue
					}
					bx, by := cp.ResolvedAbsPoint(src, dst)
					fmt.Fprintf(&sb, `          <bendpoint x="%d" y="%d"/>`+"\n",
						int(math.Round(bx)), int(math.Round(by)))
				}
				writeExchangeProps(&sb, cs.Properties, "          ")
				sb.WriteString("        </connection>\n")
			}

			sb.WriteString("      </view>\n")
		}
		sb.WriteString("    </diagrams>\n  </views>\n")
	}

	sb.WriteString("</model>\n")
	return []byte(sb.String()), nil
}

func writeExchangeRectStyle(sb *strings.Builder, r RectShapeInterface, indent string) {
	if !r.GetIsPresentationOverridden() {
		return
	}
	fr, fg, fb, hasFill := hexToRGBA(r.GetColor())
	lr, lg, lb, hasLine := hexToRGBA(r.GetStroke())
	tr, tg, tb, hasFont := hexToRGBA(r.GetFontColor())
	if !hasFill && !hasLine && !hasFont && r.GetStrokeWidth() <= 0 {
		return
	}
	lwAttr := ""
	if r.GetStrokeWidth() > 0 {
		lwAttr = fmt.Sprintf(` lineWidth="%d"`, int(math.Round(r.GetStrokeWidth())))
	}
	fmt.Fprintf(sb, "%s<style%s>\n", indent, lwAttr)
	if hasFill {
		alpha := 100
		if r.GetFillOpacity() > 0 && r.GetFillOpacity() <= 1.0 {
			alpha = int(math.Round(r.GetFillOpacity() * 100))
		}
		fmt.Fprintf(sb, `%s  <fillColor r="%d" g="%d" b="%d" a="%d"/>`+"\n", indent, fr, fg, fb, alpha)
	}
	if hasLine {
		fmt.Fprintf(sb, `%s  <lineColor r="%d" g="%d" b="%d"/>`+"\n", indent, lr, lg, lb)
	}
	if hasFont {
		fmt.Fprintf(sb, "%s  <font>\n%s    <color r=\"%d\" g=\"%d\" b=\"%d\"/>\n%s  </font>\n", indent, indent, tr, tg, tb, indent)
	}
	fmt.Fprintf(sb, "%s</style>\n", indent)
}

func writeExchangeLinkStyle(sb *strings.Builder, l LinkShapeInterface, indent string) {
	if !l.GetIsPresentationOverridden() {
		return
	}
	lr, lg, lb, hasLine := hexToRGBA(l.GetStroke())
	if !hasLine && l.GetStrokeWidth() <= 0 {
		return
	}
	lwAttr := ""
	if l.GetStrokeWidth() > 0 {
		lwAttr = fmt.Sprintf(` lineWidth="%d"`, int(math.Round(l.GetStrokeWidth())))
	}
	fmt.Fprintf(sb, "%s<style%s>\n", indent, lwAttr)
	if hasLine {
		fmt.Fprintf(sb, `%s  <lineColor r="%d" g="%d" b="%d"/>`+"\n", indent, lr, lg, lb)
	}
	fmt.Fprintf(sb, "%s</style>\n", indent)
}

package models

import (
	"encoding/base64"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"

	load "github.com/fullstack-lang/gong/lib/load/go/models"
	markdown "github.com/fullstack-lang/gong/lib/markdown/go/models"
)

func (stager *Stager) findRootLibrary() *Library {
	if stager == nil || stager.stage == nil {
		return nil
	}
	libs := stager.stage.GetInstancesByOrder[*Library]()
	for _, lib := range libs {
		if lib != nil && lib.IsRootLibrary {
			return lib
		}
	}
	if len(libs) > 0 {
		return libs[0]
	}
	return nil
}

// GetSelectedSpecification returns the currently selected Specification (IsSelected == true)
// in the stage, falling back to the first staged Specification if none is marked IsSelected yet.
func (stager *Stager) GetSelectedSpecification() *Specification {
	if stager == nil || stager.stage == nil {
		return nil
	}
	var ordered []*Specification
	seen := make(map[*Specification]bool)
	if root := stager.findRootLibrary(); root != nil {
		for _, sp := range root.Specifications {
			if sp != nil && stager.stage.IsStaged(sp) && !seen[sp] {
				ordered = append(ordered, sp)
				seen[sp] = true
			}
		}
	}
	for _, sp := range stager.stage.GetInstancesByOrder[*Specification]() {
		if sp != nil && stager.stage.IsStaged(sp) && !seen[sp] {
			ordered = append(ordered, sp)
			seen[sp] = true
		}
	}
	for _, sp := range ordered {
		if sp.IsSelected {
			return sp
		}
	}
	if len(ordered) > 0 {
		return ordered[0]
	}
	return nil
}

// SelectSpecification marks target as the active Specification (setting IsSelected=false on others).
func (stager *Stager) SelectSpecification(target *Specification) {
	if stager == nil || stager.stage == nil || target == nil {
		return
	}
	for _, sp := range stager.stage.GetInstancesByOrder[*Specification]() {
		if sp != nil {
			sp.IsSelected = (sp == target)
		}
	}
}

// ux_markdown refreshes the live lib/markdown stage with the rendered document
// for the currently selected ReqIF Specification, honoring Specification, SpecObjectType,
// and AttributeDefinition rendering settings.
func (stager *Stager) ux_markdown() {
	if stager == nil || stager.markdownStage == nil {
		return
	}

	stager.markdownStage.Reset()

	title, mdText := stager.buildSelectedSpecificationMarkdown(stager.markdownStage)
	(&markdown.Content{
		Name:    title,
		Content: mdText,
	}).Stage(stager.markdownStage)

	stager.markdownStage.Commit()
}

// BuildSelectedSpecificationMarkdown renders the currently selected Specification
// as a standalone Markdown (.md) string.
func (stager *Stager) BuildSelectedSpecificationMarkdown() string {
	if stager == nil || stager.stage == nil {
		return ""
	}
	_, mdText := stager.buildSelectedSpecificationMarkdown(nil)
	return mdText
}

// BuildSpecificationMarkdown renders a specific ReqIF Specification into a standalone
// Markdown (.md) document.
func (stager *Stager) BuildSpecificationMarkdown(sp *Specification) string {
	if stager == nil || stager.stage == nil || sp == nil {
		return ""
	}
	_, mdText := stager.buildSpecificationMarkdown(sp, nil)
	return mdText
}

// ExportMarkdown downloads the currently selected Specification as a standalone .md file.
func (stager *Stager) ExportMarkdown() (string, error) {
	return stager.ExportSpecificationMarkdown(stager.GetSelectedSpecification())
}

// ExportSpecificationMarkdown renders sp to Markdown and stages a FileToDownload onto loadStage.
func (stager *Stager) ExportSpecificationMarkdown(sp *Specification) (string, error) {
	var mdText string
	downloadName := "specification.md"

	if sp != nil {
		mdText = stager.BuildSpecificationMarkdown(sp)
		if slug := slugifyReqFilename(sp.Name); slug != "" {
			downloadName = slug + ".md"
		}
	} else {
		mdText = stager.BuildSelectedSpecificationMarkdown()
	}

	mdBase64 := base64.StdEncoding.EncodeToString([]byte(mdText))

	targetLoadStage := stager.activeExportLoadStage()
	if targetLoadStage != nil {
		targetLoadStage.Reset()
		(&load.FileToDownload{
			Name:                 "PROMPT_SAVE_FILE_DIALOG_" + downloadName,
			Base64EncodedContent: mdBase64,
		}).Stage(targetLoadStage)
		if targetLoadStage == stager.loadStage {
			stageLoadInputs(stager)
		}
		targetLoadStage.Commit()
	}

	if stager.probeForm != nil {
		stager.probeForm.AddNotification(time.Now(), "Exported Specification Markdown: "+downloadName)
	}

	return mdText, nil
}

func (stager *Stager) buildSelectedSpecificationMarkdown(mdStage *markdown.Stage) (title string, content string) {
	selected := stager.GetSelectedSpecification()
	if selected == nil {
		title = "ReqIF Specification"
		if root := stager.findRootLibrary(); root != nil && strings.TrimSpace(root.Name) != "" {
			title = strings.TrimSpace(root.Name)
		}
		return title, "*No Specification defined in this ReqIF library yet. Add a Specification in the tree to preview its document.*\n"
	}
	return stager.buildSpecificationMarkdown(selected, mdStage)
}

type rankedRenderedAttr struct {
	label         string
	value         string
	rank          int
	showInTitle   bool
	showInSubject bool
	showInTable   bool
}

type specRequirementRow struct {
	prefix     string
	title      string
	typeName   string
	tableAttrs []rankedRenderedAttr
	object     *SpecObject
}

func (stager *Stager) buildSpecificationMarkdown(sp *Specification, mdStage *markdown.Stage) (title string, content string) {
	rootLib := stager.findRootLibrary()
	useSmartDefaults := !hasAnyRenderingConfigured(stager.stage)

	useHeadingNumbering := sp.IsWithHeadingNumbering
	if useSmartDefaults {
		useHeadingNumbering = true
	}

	specTitle := strings.TrimSpace(sp.Name)
	if specTitle == "" {
		specTitle = "Untitled Specification"
	}
	title = specTitle

	// Pre-index staged SpecRelations by Source and Target SpecObject
	outgoingRels := make(map[*SpecObject][]*SpecRelation)
	incomingRels := make(map[*SpecObject][]*SpecRelation)
	for _, sr := range stager.stage.GetInstancesByOrder[*SpecRelation]() {
		if sr == nil || !stager.stage.IsStaged(sr) || sr.Source == nil || sr.Target == nil {
			continue
		}
		outgoingRels[sr.Source] = append(outgoingRels[sr.Source], sr)
		incomingRels[sr.Target] = append(incomingRels[sr.Target], sr)
	}

	var md strings.Builder

	// Document Title & Subtitle
	md.WriteString("# " + specTitle + "\n\n")

	if sp.Type != nil && strings.TrimSpace(sp.Type.Name) != "" {
		md.WriteString("*" + strings.TrimSpace(sp.Type.Name) + "*\n\n")
	}

	var metaParts []string
	if id := strings.TrimSpace(sp.Identifier); id != "" {
		metaParts = append(metaParts, "**Identifier:** `"+id+"`")
	}
	if rootLib != nil {
		bundleTitle := strings.TrimSpace(rootLib.Title)
		if bundleTitle == "" {
			bundleTitle = strings.TrimSpace(rootLib.Name)
		}
		if bundleTitle != "" && bundleTitle != specTitle {
			metaParts = append(metaParts, "**Bundle:** "+bundleTitle)
		}
		if ver := strings.TrimSpace(rootLib.ReqIFVersion); ver != "" {
			metaParts = append(metaParts, "**ReqIF:** "+ver)
		}
	}
	if lc := strings.TrimSpace(sp.LastChange); lc != "" {
		metaParts = append(metaParts, "**Last Change:** "+lc)
	}
	if len(metaParts) > 0 {
		md.WriteString(strings.Join(metaParts, " | ") + "\n\n")
	}

	if rootLib != nil && strings.TrimSpace(rootLib.LogoSVGFile) != "" {
		writeReqSVGMarkdown(&md, mdStage, "spec_bundle_logo", specTitle+" Logo", rootLib.LogoSVGFile, "120px")
	}

	if desc := cleanReqIFText(sp.Description); desc != "" {
		md.WriteString(desc + "\n\n")
	}

	writeSpecLevelValues(&md, sp.Values)

	if len(sp.Children) == 0 {
		md.WriteString("---\n\n*This Specification has no SpecHierarchy items yet. Use the + button on the Specification node to add sections and requirements.*\n")
		return title, md.String()
	}

	md.WriteString("---\n\n")

	visited := make(map[*SpecHierarchy]bool)
	var reqRows []specRequirementRow

	var renderNode func(sh *SpecHierarchy, fallbackPrefix string, depth int)
	renderNode = func(sh *SpecHierarchy, fallbackPrefix string, depth int) {
		if sh == nil || visited[sh] {
			return
		}
		visited[sh] = true

		prefix := strings.TrimSpace(sh.GetComputedPrefix())
		if prefix == "" {
			prefix = fallbackPrefix
		}
		prefixToken := ""
		if useHeadingNumbering && prefix != "" {
			prefixToken = prefix + " "
		}

		hLevel := depth + 2
		if hLevel < 2 {
			hLevel = 2
		}
		if hLevel > 6 {
			hLevel = 6
		}
		hashes := strings.Repeat("#", hLevel)

		so := sh.Object
		if so == nil {
			secName := strings.TrimSpace(sh.Name)
			if secName == "" {
				secName = "Section"
			}
			md.WriteString(fmt.Sprintf("%s %s%s\n\n", hashes, prefixToken, secName))
			if desc := cleanReqIFText(sh.Description); desc != "" {
				md.WriteString(desc + "\n\n")
			}
		} else {
			showIdentifier, showName, showRelations, isHeading := resolveSpecObjectTypeFlags(so, useSmartDefaults)
			renderedAttrs := collectRenderedSpecObjectAttrs(so, isHeading, useSmartDefaults)

			titleStr := buildSpecObjectRenderedTitle(so, showIdentifier, showName, isHeading, renderedAttrs)
			subjectStr := buildSpecObjectRenderedSubject(renderedAttrs)
			var tableAttrs []rankedRenderedAttr
			for _, ra := range renderedAttrs {
				if ra.showInTable {
					tableAttrs = append(tableAttrs, ra)
				}
			}

			if isHeading {
				md.WriteString(fmt.Sprintf("%s %s%s\n\n", hashes, prefixToken, titleStr))
				if subjectStr != "" && subjectStr != titleStr {
					md.WriteString(subjectStr + "\n\n")
				}
				if desc := cleanReqIFText(so.Description); desc != "" && desc != titleStr && desc != subjectStr {
					md.WriteString("*" + desc + "*\n\n")
				}
				writeSpecObjectDetailsTable(&md, so, tableAttrs, showRelations, outgoingRels[so], incomingRels[so], useSmartDefaults)
			} else {
				typeName := ""
				if so.Type != nil {
					typeName = strings.TrimSpace(so.Type.Name)
				}
				reqRows = append(reqRows, specRequirementRow{
					prefix:     prefix,
					title:      titleStr,
					typeName:   typeName,
					tableAttrs: tableAttrs,
					object:     so,
				})

				headingLine := fmt.Sprintf("%s %s**%s**", hashes, prefixToken, titleStr)
				if typeName != "" {
					headingLine += " — *" + typeName + "*"
				}
				md.WriteString(headingLine + "\n\n")

				if subjectStr != "" {
					md.WriteString("> " + strings.ReplaceAll(subjectStr, "\n", "\n> ") + "\n\n")
				}
				if desc := cleanReqIFText(so.Description); desc != "" && desc != subjectStr {
					md.WriteString("*" + desc + "*\n\n")
				}
				writeSpecObjectDetailsTable(&md, so, tableAttrs, showRelations, outgoingRels[so], incomingRels[so], useSmartDefaults)
			}
		}

		for idx, child := range sh.Children {
			childFallback := fmt.Sprintf("%s.%d", prefix, idx+1)
			renderNode(child, childFallback, depth+1)
		}
	}

	for idx, child := range sp.Children {
		renderNode(child, strconv.Itoa(idx+1), 0)
	}

	if len(reqRows) > 0 {
		writeSpecificationTraceabilityMatrix(&md, reqRows, useHeadingNumbering, outgoingRels, incomingRels)
	}

	return title, md.String()
}

func resolveSpecObjectTypeFlags(so *SpecObject, useSmartDefaults bool) (showIdentifier, showName, showRelations, isHeading bool) {
	if so == nil {
		return false, false, false, false
	}
	if so.Type != nil {
		_, showIdentifier, showName, showRelations, isHeading = effectiveSpecObjectTypeRendering(so.Type, useSmartDefaults)
		if strings.TrimSpace(so.ChapterName) != "" && useSmartDefaults {
			isHeading = true
		}
		return showIdentifier, showName, showRelations, isHeading
	}
	isHeading = strings.TrimSpace(so.ChapterName) != ""
	return false, false, !isHeading, isHeading
}

func findSpecObjectTypeAttrDef(sot *SpecObjectType, candidates ...string) (*AttributeDefinition, int) {
	if sot == nil {
		return nil, 0
	}
	for idx, ad := range sot.SpecAttributes {
		if ad == nil {
			continue
		}
		trimmed := strings.TrimSpace(ad.Name)
		for _, c := range candidates {
			if trimmed == c {
				return ad, idx + 1
			}
		}
	}
	return nil, 0
}

func collectRenderedSpecObjectAttrs(so *SpecObject, isHeading bool, useSmartDefaults bool) []rankedRenderedAttr {
	if so == nil {
		return nil
	}

	var result []rankedRenderedAttr
	coveredDefs := make(map[*AttributeDefinition]bool)

	// 1. Convenience PUID
	puidDef, puidIdx := findSpecObjectTypeAttrDef(so.Type, "ReqIF.ForeignID", "IE PUID", "PUID")
	puidVal := strings.TrimSpace(so.PUID)
	if puidVal == "" && puidDef != nil {
		puidVal = findExplicitValueByDef(so.Values, puidDef)
	}
	if puidDef != nil {
		coveredDefs[puidDef] = true
		if puidVal != "" {
			tbl, ttl, subj, rnk := effectiveAttrRendering(puidDef, true, isHeading, puidIdx, useSmartDefaults)
			result = append(result, rankedRenderedAttr{
				label: puidDef.Name, value: puidVal, rank: rnk,
				showInTable: tbl, showInTitle: ttl, showInSubject: subj,
			})
		}
	} else if puidVal != "" {
		result = append(result, rankedRenderedAttr{
			label: "PUID", value: puidVal, rank: 1,
			showInTitle: !isHeading,
		})
	}

	// 2. Convenience ChapterName
	chapDef, chapIdx := findSpecObjectTypeAttrDef(so.Type, "ReqIF.ChapterName", "ChapterName")
	chapVal := cleanReqIFText(so.ChapterName)
	if chapVal == "" && chapDef != nil {
		chapVal = findExplicitValueByDef(so.Values, chapDef)
	}
	if chapDef != nil {
		coveredDefs[chapDef] = true
		if chapVal != "" {
			tbl, ttl, subj, rnk := effectiveAttrRendering(chapDef, true, isHeading, chapIdx, useSmartDefaults)
			result = append(result, rankedRenderedAttr{
				label: chapDef.Name, value: chapVal, rank: rnk,
				showInTable: tbl, showInTitle: ttl, showInSubject: subj,
			})
		}
	} else if chapVal != "" {
		result = append(result, rankedRenderedAttr{
			label: "ChapterName", value: chapVal, rank: 1,
			showInTitle: true,
		})
	}

	// 3. Convenience Text
	textDef, textIdx := findSpecObjectTypeAttrDef(so.Type, "ReqIF.Text", "Text")
	textVal := cleanReqIFText(so.Text)
	if textVal == "" && textDef != nil {
		textVal = findExplicitValueByDef(so.Values, textDef)
	}
	if textDef != nil {
		coveredDefs[textDef] = true
		if textVal != "" {
			tbl, ttl, subj, rnk := effectiveAttrRendering(textDef, true, isHeading, textIdx, useSmartDefaults)
			result = append(result, rankedRenderedAttr{
				label: textDef.Name, value: textVal, rank: rnk,
				showInTable: tbl, showInTitle: ttl, showInSubject: subj,
			})
		}
	} else if textVal != "" {
		result = append(result, rankedRenderedAttr{
			label: "Text", value: textVal, rank: 2,
			showInSubject: true,
		})
	}

	// 4. Custom AttributeValues on so.Values
	for idx, av := range so.Values {
		if av == nil {
			continue
		}
		if av.Definition != nil && coveredDefs[av.Definition] {
			continue
		}
		lbl, val, ok := formatAttributeValue(av)
		if !ok {
			continue
		}
		if av.Definition != nil {
			tbl, ttl, subj, rnk := effectiveAttrRendering(av.Definition, true, isHeading, idx+4, useSmartDefaults)
			result = append(result, rankedRenderedAttr{
				label: lbl, value: val, rank: rnk,
				showInTable: tbl, showInTitle: ttl, showInSubject: subj,
			})
		} else {
			result = append(result, rankedRenderedAttr{
				label: lbl, value: val, rank: 10 + idx,
				showInTable: true,
			})
		}
	}

	slices.SortStableFunc(result, func(a, b rankedRenderedAttr) int {
		if a.rank < b.rank {
			return -1
		}
		if a.rank > b.rank {
			return 1
		}
		return 0
	})
	return result
}

func findExplicitValueByDef(values []*AttributeValue, def *AttributeDefinition) string {
	for _, av := range values {
		if av != nil && av.Definition == def {
			if _, val, ok := formatAttributeValue(av); ok {
				return val
			}
		}
	}
	return ""
}

func buildSpecObjectRenderedTitle(
	so *SpecObject,
	showIdentifier bool,
	showName bool,
	isHeading bool,
	attrs []rankedRenderedAttr,
) string {
	var parts []string
	appendPart := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if !slices.Contains(parts, s) {
			parts = append(parts, s)
		}
	}

	if showIdentifier {
		appendPart(so.Identifier)
	}
	if showName {
		appendPart(so.Name)
	}
	for _, ra := range attrs {
		if ra.showInTitle {
			appendPart(ra.value)
		}
	}

	if len(parts) == 0 {
		if isHeading && strings.TrimSpace(so.ChapterName) != "" {
			appendPart(so.ChapterName)
		}
		appendPart(so.PUID)
		if len(parts) == 0 {
			appendPart(so.Name)
		}
		if len(parts) == 0 {
			appendPart(so.Identifier)
		}
	}
	if len(parts) == 0 {
		return "SpecObject"
	}
	return strings.Join(parts, " - ")
}

func buildSpecObjectRenderedSubject(attrs []rankedRenderedAttr) string {
	var parts []string
	for _, ra := range attrs {
		if ra.showInSubject && strings.TrimSpace(ra.value) != "" {
			parts = append(parts, strings.TrimSpace(ra.value))
		}
	}
	return strings.Join(parts, "\n\n")
}

func formatAttributeValue(av *AttributeValue) (label string, value string, ok bool) {
	if av == nil {
		return "", "", false
	}
	if av.Definition != nil && strings.TrimSpace(av.Definition.Name) != "" {
		label = strings.TrimSpace(av.Definition.Name)
	} else {
		label = strings.TrimSpace(av.Name)
	}
	if label == "" {
		label = "Attribute"
	}

	var kind DatatypeKind
	if av.Definition != nil && av.Definition.Datatype != nil {
		kind = av.Definition.Datatype.Kind
	}

	switch kind {
	case DATATYPE_ENUMERATION:
		var names []string
		for _, ev := range av.EnumValues {
			if ev != nil && strings.TrimSpace(ev.Name) != "" {
				names = append(names, strings.TrimSpace(ev.Name))
			}
		}
		if len(names) == 0 {
			return label, "", false
		}
		return label, strings.Join(names, ", "), true
	case DATATYPE_XHTML:
		v := cleanReqIFText(av.XHTMLValue)
		if v == "" {
			v = cleanReqIFText(av.StringValue)
		}
		return label, v, v != ""
	case DATATYPE_STRING:
		v := strings.TrimSpace(av.StringValue)
		return label, v, v != ""
	case DATATYPE_INTEGER:
		return label, strconv.Itoa(av.IntValue), true
	case DATATYPE_REAL:
		return label, strconv.FormatFloat(av.RealValue, 'f', -1, 64), true
	case DATATYPE_BOOLEAN:
		return label, strconv.FormatBool(av.BoolValue), true
	case DATATYPE_DATE:
		v := strings.TrimSpace(av.DateValue)
		return label, v, v != ""
	default:
		if len(av.EnumValues) > 0 {
			var names []string
			for _, ev := range av.EnumValues {
				if ev != nil && strings.TrimSpace(ev.Name) != "" {
					names = append(names, strings.TrimSpace(ev.Name))
				}
			}
			if len(names) > 0 {
				return label, strings.Join(names, ", "), true
			}
		}
		if v := cleanReqIFText(av.XHTMLValue); v != "" {
			return label, v, true
		}
		if v := strings.TrimSpace(av.StringValue); v != "" {
			return label, v, true
		}
		if v := strings.TrimSpace(av.DateValue); v != "" {
			return label, v, true
		}
		return label, "", false
	}
}

func writeSpecLevelValues(md *strings.Builder, values []*AttributeValue) {
	wroteAny := false
	for _, av := range values {
		if av == nil {
			continue
		}
		lbl, val, ok := formatAttributeValue(av)
		if !ok {
			continue
		}
		md.WriteString(fmt.Sprintf("- **%s:** %s\n", lbl, strings.ReplaceAll(val, "\n", " ")))
		wroteAny = true
	}
	if wroteAny {
		md.WriteString("\n")
	}
}

func formatSpecObjectShortRef(so *SpecObject, useSmartDefaults bool) string {
	if so == nil {
		return "?"
	}
	showID, showName, _, isHeading := resolveSpecObjectTypeFlags(so, useSmartDefaults)
	attrs := collectRenderedSpecObjectAttrs(so, isHeading, useSmartDefaults)
	t := buildSpecObjectRenderedTitle(so, showID, showName, isHeading, attrs)
	if isHeading && strings.TrimSpace(so.PUID) != "" && !strings.Contains(t, so.PUID) {
		return fmt.Sprintf("`%s` (%s)", strings.TrimSpace(so.PUID), t)
	}
	return "`" + t + "`"
}

func writeSpecObjectDetailsTable(
	md *strings.Builder,
	so *SpecObject,
	tableAttrs []rankedRenderedAttr,
	showRelations bool,
	outgoing []*SpecRelation,
	incoming []*SpecRelation,
	useSmartDefaults bool,
) {
	if so == nil {
		return
	}

	var rows [][2]string
	for _, ra := range tableAttrs {
		rows = append(rows, [2]string{"*" + ra.label + "*", ra.value})
	}

	if showRelations {
		for _, sr := range outgoing {
			relType := "LinksTo"
			if sr.Type != nil && strings.TrimSpace(sr.Type.Name) != "" {
				relType = strings.TrimSpace(sr.Type.Name)
			}
			rows = append(rows, [2]string{
				fmt.Sprintf("*%s* →", relType),
				formatSpecObjectShortRef(sr.Target, useSmartDefaults),
			})
		}
		for _, sr := range incoming {
			relType := "LinkedFrom"
			if sr.Type != nil && strings.TrimSpace(sr.Type.Name) != "" {
				relType = strings.TrimSpace(sr.Type.Name)
			}
			rows = append(rows, [2]string{
				fmt.Sprintf("*%s* ←", relType),
				formatSpecObjectShortRef(sr.Source, useSmartDefaults),
			})
		}
	}

	if len(so.IF_to_allocations) > 0 {
		var allocs []string
		for _, a := range so.IF_to_allocations {
			if a != nil && strings.TrimSpace(a.GetName()) != "" {
				allocs = append(allocs, "`"+strings.TrimSpace(a.GetName())+"`")
			}
		}
		if len(allocs) > 0 {
			rows = append(rows, [2]string{"*Allocated To*", strings.Join(allocs, ", ")})
		}
	}

	if len(so.IF_to_verifications) > 0 {
		var verifs []string
		for _, v := range so.IF_to_verifications {
			if v == nil || strings.TrimSpace(v.GetName()) == "" {
				continue
			}
			if m := strings.TrimSpace(v.GetVerificationMethod()); m != "" {
				verifs = append(verifs, fmt.Sprintf("`%s` (%s)", strings.TrimSpace(v.GetName()), m))
			} else {
				verifs = append(verifs, "`"+strings.TrimSpace(v.GetName())+"`")
			}
		}
		if len(verifs) > 0 {
			rows = append(rows, [2]string{"*Verified By*", strings.Join(verifs, ", ")})
		}
	}

	if len(rows) == 0 {
		return
	}

	md.WriteString("| Property | Value |\n|---|---|\n")
	for _, r := range rows {
		md.WriteString(fmt.Sprintf("| %s | %s |\n",
			escapeReqMDTableCell(r[0]),
			escapeReqMDTableCell(r[1]),
		))
	}
	md.WriteString("\n")
}

func writeSpecificationTraceabilityMatrix(
	md *strings.Builder,
	rows []specRequirementRow,
	useHeadingNumbering bool,
	outgoingRels map[*SpecObject][]*SpecRelation,
	incomingRels map[*SpecObject][]*SpecRelation,
) {
	hasDownstreamHooks := false
	for _, r := range rows {
		if r.object != nil && (len(r.object.IF_to_allocations) > 0 || len(r.object.IF_to_verifications) > 0) {
			hasDownstreamHooks = true
			break
		}
	}

	md.WriteString("---\n\n## Traceability Matrix\n\n")
	if hasDownstreamHooks {
		md.WriteString("| Section | Requirement | Type | Attributes | Relations | Allocation & V&V |\n")
		md.WriteString("|---|---|---|---|---|---|\n")
	} else {
		md.WriteString("| Section | Requirement | Type | Attributes | Relations |\n")
		md.WriteString("|---|---|---|---|---|\n")
	}

	for _, r := range rows {
		so := r.object
		if so == nil {
			continue
		}
		secLabel := "—"
		if useHeadingNumbering && r.prefix != "" {
			secLabel = r.prefix
		}

		var attrs []string
		for _, ra := range r.tableAttrs {
			attrs = append(attrs, ra.label+": "+ra.value)
		}

		var rels []string
		for _, sr := range outgoingRels[so] {
			relType := "→"
			if sr.Type != nil && strings.TrimSpace(sr.Type.Name) != "" {
				relType = "«" + strings.TrimSpace(sr.Type.Name) + "» →"
			}
			targetID := "?"
			if sr.Target != nil {
				targetID = nonEmptyReqStr(sr.Target.PUID, sr.Target.Name)
			}
			rels = append(rels, relType+" "+targetID)
		}
		for _, sr := range incomingRels[so] {
			relType := "←"
			if sr.Type != nil && strings.TrimSpace(sr.Type.Name) != "" {
				relType = "«" + strings.TrimSpace(sr.Type.Name) + "» ←"
			}
			srcID := "?"
			if sr.Source != nil {
				srcID = nonEmptyReqStr(sr.Source.PUID, sr.Source.Name)
			}
			rels = append(rels, relType+" "+srcID)
		}

		attrCell := "—"
		if len(attrs) > 0 {
			attrCell = escapeReqMDTableCell(strings.Join(attrs, ", "))
		}
		relCell := "—"
		if len(rels) > 0 {
			relCell = escapeReqMDTableCell(strings.Join(rels, "; "))
		}

		if hasDownstreamHooks {
			var hooks []string
			for _, a := range so.IF_to_allocations {
				if a != nil && strings.TrimSpace(a.GetName()) != "" {
					hooks = append(hooks, "→ "+strings.TrimSpace(a.GetName()))
				}
			}
			for _, v := range so.IF_to_verifications {
				if v != nil && strings.TrimSpace(v.GetName()) != "" {
					if m := strings.TrimSpace(v.GetVerificationMethod()); m != "" {
						hooks = append(hooks, fmt.Sprintf("✓ %s (%s)", strings.TrimSpace(v.GetName()), m))
					} else {
						hooks = append(hooks, "✓ "+strings.TrimSpace(v.GetName()))
					}
				}
			}
			hookCell := "—"
			if len(hooks) > 0 {
				hookCell = escapeReqMDTableCell(strings.Join(hooks, "; "))
			}
			md.WriteString(fmt.Sprintf("| %s | **%s** | %s | %s | %s | %s |\n",
				escapeReqMDTableCell(secLabel),
				escapeReqMDTableCell(r.title),
				escapeReqMDTableCell(r.typeName),
				attrCell,
				relCell,
				hookCell,
			))
		} else {
			md.WriteString(fmt.Sprintf("| %s | **%s** | %s | %s | %s |\n",
				escapeReqMDTableCell(secLabel),
				escapeReqMDTableCell(r.title),
				escapeReqMDTableCell(r.typeName),
				attrCell,
				relCell,
			))
		}
	}
	md.WriteString("\n")
}

func nonEmptyReqStr(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return strings.TrimSpace(primary)
	}
	return strings.TrimSpace(fallback)
}

func escapeReqMDTableCell(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\r", "")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", "\\|")
	return s
}

// cleanReqIFText converts ReqIF XHTML fragments (e.g. <xhtml:div>...</xhtml:div>)
// into clean readable Markdown/plain text while leaving plain text untouched.
func cleanReqIFText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if !strings.Contains(trimmed, "<xhtml:") && !strings.HasPrefix(trimmed, "<div") && !strings.HasPrefix(trimmed, "<p") {
		return trimmed
	}

	replacer := strings.NewReplacer(
		"<xhtml:br/>", "\n",
		"<xhtml:br />", "\n",
		"<xhtml:br>", "\n",
		"<br/>", "\n",
		"<br />", "\n",
		"</xhtml:p>", "\n\n",
		"</p>", "\n\n",
		"</xhtml:div>", "\n",
		"</div>", "\n",
		"<xhtml:li>", "- ",
		"<li>", "- ",
		"</xhtml:li>", "\n",
		"</li>", "\n",
		"<xhtml:strong>", "**",
		"</xhtml:strong>", "**",
		"<xhtml:b>", "**",
		"</xhtml:b>", "**",
		"<xhtml:em>", "*",
		"</xhtml:em>", "*",
		"<xhtml:i>", "*",
		"</xhtml:i>", "*",
	)
	s := replacer.Replace(trimmed)

	var out strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '<' {
			inTag = true
			continue
		}
		if c == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			out.WriteByte(c)
		}
	}

	unescaped := html.UnescapeString(out.String())
	lines := strings.Split(unescaped, "\n")
	var cleanedLines []string
	blankCount := 0
	for _, l := range lines {
		cl := strings.TrimRight(l, " \t\r")
		if strings.TrimSpace(cl) == "" {
			blankCount++
			if blankCount <= 1 && len(cleanedLines) > 0 {
				cleanedLines = append(cleanedLines, "")
			}
			continue
		}
		blankCount = 0
		cleanedLines = append(cleanedLines, strings.TrimSpace(cl))
	}
	return strings.TrimSpace(strings.Join(cleanedLines, "\n"))
}

func slugifyReqFilename(raw string) string {
	slug := strings.ToLower(strings.TrimSpace(raw))
	slug = strings.NewReplacer(" ", "-", "/", "-", ":", "-", "\\", "-", "—", "-").Replace(slug)
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	return strings.Trim(slug, "-")
}

func writeReqSVGMarkdown(
	md *strings.Builder,
	mdStage *markdown.Stage,
	key string,
	alt string,
	svgPayload string,
	widthQuery string,
) {
	trimmed := strings.TrimSpace(svgPayload)
	if idx := strings.Index(trimmed, "<svg"); idx != -1 {
		if endTag := strings.Index(trimmed[idx:], ">"); endTag != -1 {
			openTag := trimmed[idx : idx+endTag]
			if !strings.Contains(openTag, "xmlns=") {
				trimmed = trimmed[:idx+4] + ` xmlns="http://www.w3.org/2000/svg"` + trimmed[idx+4:]
			}
		}
	}
	safeAlt := strings.NewReplacer("[", "(", "]", ")", "\r", " ", "\n", " ").Replace(strings.TrimSpace(alt))
	if safeAlt == "" {
		safeAlt = "Logo"
	}
	if mdStage != nil {
		(&markdown.SvgImage{
			Name:    key,
			Content: trimmed,
		}).Stage(mdStage)
		if widthQuery != "" {
			md.WriteString(fmt.Sprintf("![%s](svg:%s?width=%s)\n\n", safeAlt, key, widthQuery))
		} else {
			md.WriteString(fmt.Sprintf("![%s](svg:%s)\n\n", safeAlt, key))
		}
		return
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(trimmed))
	md.WriteString(fmt.Sprintf("![%s](data:image/svg+xml;base64,%s)\n\n", safeAlt, encoded))
}

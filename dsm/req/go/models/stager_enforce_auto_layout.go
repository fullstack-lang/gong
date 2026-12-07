package models

// enforceAutoLayout enforces that all ReqIF diagrams in auto layout mode
// have their SpecObject and SpecRelation shapes laid out according to the
// Specification hierarchy, traceability links, and element order.
func (stager *Stager) enforceAutoLayout() (needCommit bool) {
	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramReq]() {
		if !diagram.IsInAutoLayoutMode {
			continue
		}
		if layoutDiagram(diagram, stager) {
			needCommit = true
		}
	}
	return
}

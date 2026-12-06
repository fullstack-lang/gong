package models

// enforceAutoLayout enforces that all Book diagrams in auto layout mode
// have their shapes laid out according to the abstract hierarchy and order.
func (stager *Stager) enforceAutoLayout() (needCommit bool) {
	for _, diagram := range stager.stage.GetInstancesSorted[*DiagramBook]() {
		if !diagram.IsInAutoLayoutMode {
			continue
		}
		if layoutDiagram(diagram, stager) {
			needCommit = true
		}
	}
	return
}

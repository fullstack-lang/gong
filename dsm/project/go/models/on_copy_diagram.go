package models

func onCopyDiagram(stager *Stager, diagram *Diagram) func() {
	return func() {
		newDiagram := new(Diagram)
		newDiagram.Name = diagram.Name + " copy"
		newDiagram.IsEditable_ = true
		newDiagram.IsInAutoLayoutMode = diagram.IsInAutoLayoutMode
		newDiagram.LayoutIgnoreTasks = diagram.LayoutIgnoreTasks
		newDiagram.LayoutIgnoreProducts = diagram.LayoutIgnoreProducts
		newDiagram.LayoutIgnoreResources = diagram.LayoutIgnoreResources
		newDiagram.IsTimeDiagram = diagram.IsTimeDiagram
		newDiagram.TimeDiagramType = diagram.TimeDiagramType
		newDiagram.DrawVerticalTimeLines = diagram.DrawVerticalTimeLines
		newDiagram.DrawSecondaryVerticalTimeLines = diagram.DrawSecondaryVerticalTimeLines
		newDiagram.HideWeekendsPeriod = diagram.HideWeekendsPeriod
		newDiagram.DisplayOverload = diagram.DisplayOverload
		newDiagram.UseManualStartAndEndDates = diagram.UseManualStartAndEndDates
		newDiagram.ManualStart = diagram.ManualStart
		newDiagram.ManualEnd = diagram.ManualEnd
		newDiagram.TimeStep = diagram.TimeStep
		newDiagram.TimeStepScale = diagram.TimeStepScale
		newDiagram.SecondaryTimeStep = diagram.SecondaryTimeStep
		newDiagram.SecondaryTimeStepScale = diagram.SecondaryTimeStepScale
		newDiagram.LaneHeight = diagram.LaneHeight
		newDiagram.RatioBarToLaneHeight = diagram.RatioBarToLaneHeight
		newDiagram.YTopMargin = diagram.YTopMargin
		newDiagram.XLeftText = diagram.XLeftText
		newDiagram.TextHeight = diagram.TextHeight
		newDiagram.XLeftLanes = diagram.XLeftLanes
		newDiagram.XRightMargin = diagram.XRightMargin
		newDiagram.DateYOffset = diagram.DateYOffset
		newDiagram.AlignOnBeginningOfTimeScale = diagram.AlignOnBeginningOfTimeScale

		library := stager.stage.Library_Diagrams_reverseMap[diagram]
		Append(&library.Diagrams, newDiagram)

		// Copy nodes
		for _, node := range diagram.GetNodes() {
			newNode := node.GongCopy().(ConcreteType)
			newNode.SetAbstractElement(node.GetAbstractElement())
			newDiagram.AddNode(newNode)
		}

		// Copy links
		for _, link := range diagram.GetLinks() {
			newLink := link.GongCopy().(AssociationConcreteType)
			if ct, ok := link.(ConcreteType); ok {
				if newCT, ok := newLink.(ConcreteType); ok {
					newCT.SetAbstractElement(ct.GetAbstractElement())
				}
			}
			newLink.SetAbstractStartElement(link.GetAbstractStartElement())
			newLink.SetAbstractEndElement(link.GetAbstractEndElement())
			newDiagram.AddLink(newLink)
		}

		stager.stage.StageBranch(newDiagram)
		stager.stage.Commit()
	}
}

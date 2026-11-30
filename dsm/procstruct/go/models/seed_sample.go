package models

import (
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
)

// PopulateSampleATCCStage populates a complete Air Traffic Control Center (ATCC)
// Multi-DSM dataset spanning dsm/structure, dsm/process, and dsm/procstruct,
// exercising all five pivot concepts (System, Part, Resource, Participant, Data).
func PopulateSampleATCCStage(stage *Stage) {
	sStage := stage.StructureStage
	pStage := stage.ProcessStage

	// =========================================================================
	// 1. Structure Viewpoint (stage_structure.go)
	// =========================================================================
	sLib := (&structure.Library{
		Name:                   "ATCC System Architecture Library",
		Description:            "Architectural decomposition of an En-Route Air Traffic Control Center (ATCC).",
		IsRootLibrary:          true,
		NbPixPerCharacter:      8.0,
		IsSystemesNodeExpanded: true,
		IsDatasNodeExpanded:    true,
	}).Stage(sStage)
	sLib.SetIsExpanded(true)

	sysSDP := (&structure.System{
		Name:        "Surveillance Data Processor",
		Description: "Safety-critical multi-sensor surveillance tracker fusing monopulse SSR & ADS-B plots.",
	}).Stage(sStage)

	sysFDPS := (&structure.System{
		Name:        "Flight Data Processing System",
		Description: "ICAO flight plan correlation, 4D trajectory prediction, and conflict probing subsystem.",
	}).Stage(sStage)

	sysCWP := (&structure.System{
		Name:        "Controller Working Position",
		Description: "High-resolution tactical air situation display and electronic flight strip console.",
	}).Stage(sStage)

	// Structure Data payloads (// gong:export)
	sDataPlot := (&structure.Data{
		Name:        "ASTERIX Cat048 Target Report",
		Acronym:     "CAT048",
		Description: "EUROCONTROL ASTERIX Category 048 monoradar target report.",
	}).Stage(sStage)

	sDataTrack := (&structure.Data{
		Name:        "Fused System Track",
		Acronym:     "STRK",
		Description: "ASTERIX Cat062 multi-sensor fused 3D position and velocity state vector.",
	}).Stage(sStage)

	sDataFPL := (&structure.Data{
		Name:        "Active ICAO Flight Plan",
		Acronym:     "ICAO-FPL",
		Description: "Correlated ICAO Doc 4444 active flight plan record.",
	}).Stage(sStage)

	sData4DT := (&structure.Data{
		Name:        "Cleared 4D Trajectory",
		Acronym:     "4DT",
		Description: "Predicted 4D route and altitude profile with sector boundary estimates.",
	}).Stage(sStage)

	sLib.RootDatas = []*structure.Data{sDataPlot, sDataTrack, sDataFPL, sData4DT}

	// Parts & Ports inside Air Traffic Control Center
	extRadar := (&structure.Part{
		Name:        "Primary/SSR Radar Station",
		Description: "External L/S-Band monopulse secondary surveillance radar site.",
	}).Stage(sStage)

	pTrackerIn := (&structure.Port{Name: "RadarIn"}).Stage(sStage)
	pTrackerOut := (&structure.Port{Name: "TrackOut"}).Stage(sStage)
	partTracker := (&structure.Part{
		Name:        "Surveillance Tracker",
		Description: "Redundant surveillance tracking partition.",
		Type:        sysSDP,
		Ports:       []*structure.Port{pTrackerIn, pTrackerOut},
	}).Stage(sStage)

	pFDPSIn := (&structure.Port{Name: "TrackIn"}).Stage(sStage)
	pFDPSOut := (&structure.Port{Name: "ProfileOut"}).Stage(sStage)
	partFDPS := (&structure.Part{
		Name:        "FDPS Core",
		Description: "Dual-redundant flight plan & 4D trajectory server.",
		Type:        sysFDPS,
		Ports:       []*structure.Port{pFDPSIn, pFDPSOut},
	}).Stage(sStage)

	pCWPTrackIn := (&structure.Port{Name: "SituIn"}).Stage(sStage)
	pCWPStripIn := (&structure.Port{Name: "StripIn"}).Stage(sStage)
	partCWP := (&structure.Part{
		Name:        "Sector Suite",
		Description: "Executive and planner controller sector suite.",
		Type:        sysCWP,
		Ports:       []*structure.Port{pCWPTrackIn, pCWPStripIn},
	}).Stage(sStage)

	dfRadarToTracker := (&structure.DataFlow{
		Name:              "SSR Cat048 Feed",
		Type:              structure.DataFlow_ExternalPart2Port,
		Direction:         structure.Forward,
		StartExternalPart: extRadar,
		EndPort:           pTrackerIn,
		Datas:             []*structure.Data{sDataPlot},
	}).Stage(sStage)

	dfTrackerToFDPS := (&structure.DataFlow{
		Name:      "System Track to FDPS",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pTrackerOut,
		EndPort:   pFDPSIn,
		Datas:     []*structure.Data{sDataTrack},
	}).Stage(sStage)

	dfTrackerToCWP := (&structure.DataFlow{
		Name:      "Air Situation Track Stream",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pTrackerOut,
		EndPort:   pCWPTrackIn,
		Datas:     []*structure.Data{sDataTrack},
	}).Stage(sStage)

	dfFDPSToCWP := (&structure.DataFlow{
		Name:      "Flight Strips & 4DT to CWP",
		Type:      structure.DataFlow_Port2Port,
		Direction: structure.Forward,
		StartPort: pFDPSOut,
		EndPort:   pCWPStripIn,
		Datas:     []*structure.Data{sDataFPL, sData4DT},
	}).Stage(sStage)

	sLib.RootDataFlows = []*structure.DataFlow{dfRadarToTracker, dfTrackerToFDPS, dfTrackerToCWP, dfFDPSToCWP}

	sysATCC := (&structure.System{
		Name:            "Air Traffic Control Center",
		Description:     "En-Route Air Traffic Control Center (ATCC) top-level system.",
		SubSystemes:     []*structure.System{sysSDP, sysFDPS, sysCWP},
		Parts:           []*structure.Part{partTracker, partFDPS, partCWP},
		ExternalParts:   []*structure.Part{extRadar},
		DataFlows:       []*structure.DataFlow{dfRadarToTracker, dfTrackerToFDPS, dfTrackerToCWP, dfFDPSToCWP},
	}).Stage(sStage)
	sysATCC.SetIsExpanded(true)
	sLib.RootSystemes = []*structure.System{sysATCC}

	// Concrete DiagramStructure
	sDiag := (&structure.DiagramStructure{
		Name:            "ATCC Context & Architecture",
		IsChecked:       true,
		IsEditable_:     true,
		Width:           1180,
		Height:          640,
		DefaultBoxWidth: 230,
		DefaultBoxHeigth: 105,
	}).Stage(sStage)
	sysATCC.DiagramStructures = []*structure.DiagramStructure{sDiag}

	sysShape := (&structure.SystemShape{
		Name:   sysATCC.Name + "-" + sDiag.Name,
		System: sysATCC,
	}).Stage(sStage)
	sysShape.SetX(270)
	sysShape.SetY(45)
	sysShape.SetWidth(850)
	sysShape.SetHeight(540)
	sDiag.System_Shapes = []*structure.SystemShape{sysShape}

	extRadarShape := (&structure.ExternalPartShape{
		Name:       extRadar.Name + "-" + sDiag.Name,
		Part:       extRadar,
		TailHeigth: 160,
	}).Stage(sStage)
	extRadarShape.SetX(35)
	extRadarShape.SetY(120)
	extRadarShape.SetWidth(180)
	extRadarShape.SetHeight(72)
	sDiag.ExternalPart_Shapes = []*structure.ExternalPartShape{extRadarShape}

	mkPartShape := func(pt *structure.Part, x, y, w, h float64) *structure.PartShape {
		ps := (&structure.PartShape{
			Name: pt.Name + "-" + sDiag.Name,
			Part: pt,
		}).Stage(sStage)
		ps.SetX(x)
		ps.SetY(y)
		ps.SetWidth(w)
		ps.SetHeight(h)
		return ps
	}
	psTracker := mkPartShape(partTracker, 330, 130, 250, 115)
	psFDPS := mkPartShape(partFDPS, 330, 360, 250, 115)
	psCWP := mkPartShape(partCWP, 800, 225, 260, 150)
	sDiag.Part_Shapes = []*structure.PartShape{psTracker, psFDPS, psCWP}

	mkPortShape := func(port *structure.Port, parent *structure.PartShape, x, y float64) *structure.PortShape {
		pps := (&structure.PortShape{
			Name:            port.Name + "-" + sDiag.Name,
			Port:            port,
			ParentPartShape: parent,
		}).Stage(sStage)
		pps.SetX(x)
		pps.SetY(y)
		pps.SetWidth(16)
		pps.SetHeight(16)
		return pps
	}
	sDiag.Port_Shapes = []*structure.PortShape{
		mkPortShape(pTrackerIn, psTracker, 322, 180),
		mkPortShape(pTrackerOut, psTracker, 572, 180),
		mkPortShape(pFDPSIn, psFDPS, 445, 352),
		mkPortShape(pFDPSOut, psFDPS, 572, 410),
		mkPortShape(pCWPTrackIn, psCWP, 792, 265),
		mkPortShape(pCWPStripIn, psCWP, 792, 335),
	}

	mkStructDFShape := func(df *structure.DataFlow) *structure.DataFlowShape {
		dfs := (&structure.DataFlowShape{
			Name:         df.Name,
			DataFlow:     df,
			IsOrthogonal: true,
		}).Stage(sStage)
		dfs.SetStartOrientation(structure.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(structure.ORIENTATION_HORIZONTAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(0.5)
		for _, d := range df.Datas {
			ds := (&structure.DataShape{
				Name:          d.Name,
				Data:          d,
				DataFlow:      df,
				DataFlowShape: dfs,
			}).Stage(sStage)
			ds.SetWidth(175)
			sDiag.Data_Shapes = append(sDiag.Data_Shapes, ds)
		}
		return dfs
	}
	sDiag.DataFlow_Shapes = []*structure.DataFlowShape{
		mkStructDFShape(dfRadarToTracker),
		mkStructDFShape(dfTrackerToFDPS),
		mkStructDFShape(dfTrackerToCWP),
		mkStructDFShape(dfFDPSToCWP),
	}

	// =========================================================================
	// 2. Process Viewpoint (stage_process.go)
	// =========================================================================
	pLib := (&process.Library{
		Name:                    "ATCC En-Route Operations Library",
		Description:             "Operational ATC surveillance, flight data correlation, and tactical separation process.",
		IsRootLibrary:           true,
		NbPixPerCharacter:       8.0,
		IsProcessesNodeExpanded: true,
		IsResourcesNodeExpanded: true,
		IsDatasNodeExpanded:     true,
	}).Stage(pStage)
	pLib.SetIsExpanded(true)

	// Process Resources (// gong:export)
	resARTAS := (&process.Resource{
		Name:        "ARTAS Multi-Radar Tracker",
		Acronym:     "ARTAS",
		Description: "EUROCONTROL ARTAS multi-sensor tracker service.",
	}).Stage(pStage)

	resFDPSCluster := (&process.Resource{
		Name:        "Flight Data Server Cluster",
		Acronym:     "FDPS-SRV",
		Description: "High-availability flight plan & trajectory computation cluster.",
	}).Stage(pStage)

	resOpsSuite := (&process.Resource{
		Name:        "4K ATC Ops Display Suite",
		Acronym:     "OPS-CWP",
		Description: "Controller sector working position console.",
	}).Stage(pStage)

	pLib.RootResources = []*process.Resource{resARTAS, resFDPSCluster, resOpsSuite}

	// Process Datas (// gong:export)
	pDataRadarPlot := (&process.Data{
		Name:        "Radar Plot Stream",
		Acronym:     "PLOT",
		Description: "Incoming surveillance radar target reports.",
	}).Stage(pStage)

	pDataAirSituation := (&process.Data{
		Name:        "Correlated Air Situation",
		Acronym:     "CAS",
		Description: "Fused real-time air situation tracks.",
	}).Stage(pStage)

	pDataFlightPlan := (&process.Data{
		Name:        "Operational Flight Plan",
		Acronym:     "OFP",
		Description: "Correlated flight plan and cleared trajectory profile.",
	}).Stage(pStage)

	pLib.RootDatas = []*process.Data{pDataRadarPlot, pDataAirSituation, pDataFlightPlan}

	// Participants (swimlanes, // gong:export) & ExternalParticipant
	extSurvSensor := (&process.ExternalParticipant{
		Name: "Radar Sensor Network",
	}).Stage(pStage)

	laneSurv := (&process.Participant{
		Name: "Surveillance Fusion",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Multi-sensor surveillance fusion lane.",
			Resources:   []*process.Resource{resARTAS},
		},
	}).Stage(pStage)

	laneFlight := (&process.Participant{
		Name: "Flight Data Processing",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Flight plan correlation and 4D trajectory lane.",
			Resources:   []*process.Resource{resFDPSCluster},
		},
	}).Stage(pStage)

	laneATCO := (&process.Participant{
		Name: "Executive Controller",
		ParticipantAbstractFields: process.ParticipantAbstractFields{
			Description: "Tactical sector air traffic control lane.",
			Resources:   []*process.Resource{resOpsSuite},
		},
	}).Stage(pStage)

	taskFuse := (&process.Task{
		Name:        "Ingest & Fuse Radar Plots",
		Description: "Validate monoradar reports and update multi-sensor system tracks.",
	}).Stage(pStage)
	laneSurv.Tasks = []*process.Task{taskFuse}

	taskCorrelate := (&process.Task{
		Name:        "Correlate FPL & Predict 4DT",
		Description: "Associate tracks with active flight plans and compute 4D profile.",
	}).Stage(pStage)
	laneFlight.Tasks = []*process.Task{taskCorrelate}

	taskMonitor := (&process.Task{
		Name:        "Monitor Separation & Clear Traffic",
		Description: "Display correlated air situation and issue tactical clearances.",
	}).Stage(pStage)
	laneATCO.Tasks = []*process.Task{taskMonitor}

	pDfPlots := (&process.DataFlow{
		Name:             "Sensor Plots to Fusion",
		Type:             process.DataFlow_ExternalParticipant2Task,
		StartParticipant: extSurvSensor,
		EndTask:          taskFuse,
		Datas:            []*process.Data{pDataRadarPlot},
	}).Stage(pStage)

	pDfTracksToFPL := (&process.DataFlow{
		Name:      "Tracks to Flight Data",
		Type:      process.DataFlow_Task2Task,
		StartTask: taskFuse,
		EndTask:   taskCorrelate,
		Datas:     []*process.Data{pDataAirSituation},
	}).Stage(pStage)

	pDfFPLToATCO := (&process.DataFlow{
		Name:      "Flight Profile to Controller",
		Type:      process.DataFlow_Task2Task,
		StartTask: taskCorrelate,
		EndTask:   taskMonitor,
		Datas:     []*process.Data{pDataFlightPlan},
	}).Stage(pStage)

	pLib.RootDataFlows = []*process.DataFlow{pDfPlots, pDfTracksToFPL, pDfFPLToATCO}

	procEnRoute := (&process.Process{
		Name:                 "En-Route Tactical Control",
		Description:          "End-to-end ATCC en-route surveillance and tactical control workflow.",
		Participants:         []*process.Participant{laneSurv, laneFlight, laneATCO},
		ExternalParticipants: []*process.ExternalParticipant{extSurvSensor},
		DataFlows:            []*process.DataFlow{pDfPlots, pDfTracksToFPL, pDfFPLToATCO},
	}).Stage(pStage)
	procEnRoute.SetIsExpanded(true)
	pLib.RootProcesses = []*process.Process{procEnRoute}

	// Concrete DiagramProcess
	pDiag := (&process.DiagramProcess{
		Name:             "En-Route Control Process",
		IsChecked:        true,
		IsEditable_:      true,
		Width:            1180,
		Height:           620,
		DefaultBoxWidth:  190,
		DefaultBoxHeigth: 74,
	}).Stage(pStage)
	procEnRoute.DiagramProcesss = []*process.DiagramProcess{pDiag}

	procShape := (&process.ProcessShape{
		Name:    procEnRoute.Name + "-" + pDiag.Name,
		Process: procEnRoute,
	}).Stage(pStage)
	procShape.SetX(230)
	procShape.SetY(45)
	procShape.SetWidth(900)
	procShape.SetHeight(520)
	pDiag.Process_Shapes = []*process.ProcessShape{procShape}

	extSensorShape := (&process.ExternalParticipantShape{
		Name:                extSurvSensor.Name + "-" + pDiag.Name,
		ExternalParticipant: extSurvSensor,
		TailHeigth:          220,
	}).Stage(pStage)
	extSensorShape.SetX(30)
	extSensorShape.SetY(150)
	extSensorShape.SetWidth(160)
	extSensorShape.SetHeight(64)
	pDiag.ExternalParticipant_Shapes = []*process.ExternalParticipantShape{extSensorShape}

	mkLaneShape := func(p *process.Participant) *process.ParticipantShape {
		ls := (&process.ParticipantShape{
			Name:        p.Name + "-" + pDiag.Name,
			Participant: p,
			WidthWeight: 1.0,
		}).Stage(pStage)
		return ls
	}
	pDiag.Participant_Shapes = []*process.ParticipantShape{
		mkLaneShape(laneSurv),
		mkLaneShape(laneFlight),
		mkLaneShape(laneATCO),
	}

	pDiag.AllocatedResourceShapes = []*process.AllocatedResourceShape{
		(&process.AllocatedResourceShape{
			Name:        pDiag.Name + "-" + laneSurv.Name + "-" + resARTAS.Name,
			Participant: laneSurv,
			Resource:    resARTAS,
		}).Stage(pStage),
		(&process.AllocatedResourceShape{
			Name:        pDiag.Name + "-" + laneFlight.Name + "-" + resFDPSCluster.Name,
			Participant: laneFlight,
			Resource:    resFDPSCluster,
		}).Stage(pStage),
		(&process.AllocatedResourceShape{
			Name:        pDiag.Name + "-" + laneATCO.Name + "-" + resOpsSuite.Name,
			Participant: laneATCO,
			Resource:    resOpsSuite,
		}).Stage(pStage),
	}

	mkTaskShape := func(t *process.Task, x, y float64) *process.TaskShape {
		ts := (&process.TaskShape{
			Name:            t.Name + "-" + pDiag.Name,
			Task:            t,
			IsNameDisplayed: true,
		}).Stage(pStage)
		ts.SetX(x)
		ts.SetY(y)
		ts.SetWidth(210)
		ts.SetHeight(76)
		return ts
	}
	pDiag.Task_Shapes = []*process.TaskShape{
		mkTaskShape(taskFuse, 280, 230),
		mkTaskShape(taskCorrelate, 575, 310),
		mkTaskShape(taskMonitor, 870, 390),
	}

	mkProcDFShape := func(df *process.DataFlow) *process.DataFlowShape {
		dfs := (&process.DataFlowShape{
			Name:     df.Name,
			DataFlow: df,
		}).Stage(pStage)
		dfs.SetStartOrientation(process.ORIENTATION_HORIZONTAL)
		dfs.SetEndOrientation(process.ORIENTATION_VERTICAL)
		dfs.SetStartRatio(0.5)
		dfs.SetEndRatio(0.5)
		dfs.SetCornerOffsetRatio(1.4)
		for _, d := range df.Datas {
			ds := (&process.DataShape{
				Name:     d.Name,
				Data:     d,
				DataFlow: df,
			}).Stage(pStage)
			ds.SetWidth(175)
			pDiag.Data_Shapes = append(pDiag.Data_Shapes, ds)
		}
		return dfs
	}
	pDiag.DataFlow_Shapes = []*process.DataFlowShape{
		mkProcDFShape(pDfPlots),
		mkProcDFShape(pDfTracksToFPL),
		mkProcDFShape(pDfFPLToATCO),
	}

	// =========================================================================
	// 3. Composing Pivot Correspondence Viewpoint (stage_procstruct.go)
	// =========================================================================
	cLib := (&Library{
		Name:                              "ATCC Process-Structure Correspondence",
		Description:                       "ISO/IEC/IEEE 42010 correspondence model linking ATCC En-Route Process and System Structure viewpoints.",
		IsRootLibrary:                     true,
		NbPixPerCharacter:                 8.0,
		IsDiagramsNodeExpanded:            true,
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
	}).Stage(stage)
	cLib.SetIsExpanded(true)

	allocSurv := (&ResourceAllocation{
		Name:                "Alloc_SurveillanceChain",
		Role:                ALLOC_REALIZES,
		Rationale:           "Surveillance Tracker partition (SDP) hosts ARTAS and realizes the Surveillance Fusion lane.",
		ProcessParticipants: []*process.Participant{laneSurv},
		ProcessResources:    []*process.Resource{resARTAS},
		StructureSystems:    []*structure.System{sysSDP},
		StructureParts:      []*structure.Part{partTracker},
	}).Stage(stage)

	allocFlight := (&ResourceAllocation{
		Name:                "Alloc_FlightDataChain",
		Role:                ALLOC_REALIZES,
		Rationale:           "FDPS Core blade cluster realizes Flight Data Processing correlation and 4DT prediction.",
		ProcessParticipants: []*process.Participant{laneFlight},
		ProcessResources:    []*process.Resource{resFDPSCluster},
		StructureSystems:    []*structure.System{sysFDPS},
		StructureParts:      []*structure.Part{partFDPS},
	}).Stage(stage)

	allocCWP := (&ResourceAllocation{
		Name:                "Alloc_ControllerWorkstation",
		Role:                ALLOC_HOSTS,
		Rationale:           "Sector Suite CWP hosts the 4K Ops Display Suite used by the Executive Controller.",
		ProcessParticipants: []*process.Participant{laneATCO},
		ProcessResources:    []*process.Resource{resOpsSuite},
		StructureSystems:    []*structure.System{sysCWP},
		StructureParts:      []*structure.Part{partCWP},
	}).Stage(stage)

	allocCenter := (&ResourceAllocation{
		Name:                "Alloc_ATCC_Overall",
		Role:                ALLOC_OPERATES,
		Rationale:           "Top-level Air Traffic Control Center integrates all three operational ATC swimlanes.",
		ProcessParticipants: []*process.Participant{laneSurv, laneFlight, laneATCO},
		StructureSystems:    []*structure.System{sysATCC},
	}).Stage(stage)

	cLib.ResourceAllocations = []*ResourceAllocation{allocSurv, allocFlight, allocCWP, allocCenter}

	corrPlot := (&DataCorrespondence{
		Name:               "Map_RadarTargetPlots",
		MappingKind:        DATA_EQUIVALENT,
		TransformationRule: "Operational Radar Plot Stream is encoded on the wire as EUROCONTROL ASTERIX Cat048.",
		ProcessDatas:       []*process.Data{pDataRadarPlot},
		StructureDatas:     []*structure.Data{sDataPlot},
	}).Stage(stage)

	corrTrack := (&DataCorrespondence{
		Name:               "Map_CorrelatedAirSituation",
		MappingKind:        DATA_EQUIVALENT,
		TransformationRule: "Correlated Air Situation corresponds to ASTERIX Cat062 Fused System Track.",
		ProcessDatas:       []*process.Data{pDataAirSituation},
		StructureDatas:     []*structure.Data{sDataTrack},
	}).Stage(stage)

	corrFPL := (&DataCorrespondence{
		Name:               "Map_FlightPlanAnd4DT",
		MappingKind:        DATA_REFINES,
		TransformationRule: "Operational Flight Plan refines into Active ICAO Flight Plan and Cleared 4D Trajectory.",
		ProcessDatas:       []*process.Data{pDataFlightPlan},
		StructureDatas:     []*structure.Data{sDataFPL, sData4DT},
	}).Stage(stage)

	cLib.DataCorrespondences = []*DataCorrespondence{corrPlot, corrTrack, corrFPL}

	cDiag := (&DiagramProcstruct{
		Name:                              "ATCC Process-Structure Correspondence",
		IsChecked:                         true,
		IsEditable_:                       true,
		Width:                             1320,
		Height:                            960,
		DefaultBoxWidth:                   330,
		DefaultBoxHeigth:                  96,
		ResourceAllocations:               []*ResourceAllocation{allocSurv, allocFlight, allocCWP, allocCenter},
		DataCorrespondences:               []*DataCorrespondence{corrPlot, corrTrack, corrFPL},
		IsResourceAllocationsNodeExpanded: true,
		IsDataCorrespondencesNodeExpanded: true,
	}).Stage(stage)
	cLib.Diagrams = []*DiagramProcstruct{cDiag}

	for idx, a := range cDiag.ResourceAllocations {
		sh := (&ResourceAllocationShape{
			Name:               a.Name + "-" + cDiag.Name,
			ResourceAllocation: a,
		}).Stage(stage)
		sh.SetX(475)
		sh.SetY(92 + float64(idx)*116)
		sh.SetWidth(330)
		sh.SetHeight(96)
		cDiag.ResourceAllocation_Shapes = append(cDiag.ResourceAllocation_Shapes, sh)
	}

	baseCorrY := 92.0 + float64(len(cDiag.ResourceAllocations))*116.0 + 18.0
	for idx, c := range cDiag.DataCorrespondences {
		sh := (&DataCorrespondenceShape{
			Name:               c.Name + "-" + cDiag.Name,
			DataCorrespondence: c,
		}).Stage(stage)
		sh.SetX(475)
		sh.SetY(baseCorrY + float64(idx)*116)
		sh.SetWidth(330)
		sh.SetHeight(96)
		cDiag.DataCorrespondence_Shapes = append(cDiag.DataCorrespondence_Shapes, sh)
	}

	stage.Commit()
}

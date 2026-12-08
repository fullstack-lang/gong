// generated code - do not edit
package probe

import (
	"fmt"
	"sort"
	"strings"
	"time"

	table_models "github.com/fullstack-lang/gong/lib/table/go/models"
	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"
	maticons "github.com/fullstack-lang/maticons/maticons"

	"github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
)

const TableName = "Table"

var (
	_ = fmt.Sprintf
	_ = sort.Strings
	_ = strings.Join
	_ = maticons.BUTTON_delete
)

type tableRowUpdater struct {
	onClick func()
}

func (u *tableRowUpdater) RowUpdated(stage *table_models.Stage, row, updatedRow *table_models.Row) {
	if u.onClick != nil {
		u.onClick()
	}
}

func (probe *Probe) ux_table() {
	var tableName string
	for tbl := range probe.tableStage.Tables {
		tableName = tbl.Name
	}
	switch tableName {
	case "models.DataCorrespondence", "DataCorrespondence":
		updateStageSetTable_DataCorrespondence_Stage(probe)
	case "models.DataCorrespondenceShape", "DataCorrespondenceShape":
		updateStageSetTable_DataCorrespondenceShape_Stage(probe)
	case "models.DiagramArchi", "DiagramArchi":
		updateStageSetTable_DiagramArchi_Stage(probe)
	case "models.Library", "Library":
		updateStageSetTable_Library_Stage(probe)
	case "models.ProcessDataShape", "ProcessDataShape":
		updateStageSetTable_ProcessDataShape_Stage(probe)
	case "models.ProcessParticipantShape", "ProcessParticipantShape":
		updateStageSetTable_ProcessParticipantShape_Stage(probe)
	case "models.ProcessResourceShape", "ProcessResourceShape":
		updateStageSetTable_ProcessResourceShape_Stage(probe)
	case "models.ResourceAllocation", "ResourceAllocation":
		updateStageSetTable_ResourceAllocation_Stage(probe)
	case "models.ResourceAllocationShape", "ResourceAllocationShape":
		updateStageSetTable_ResourceAllocationShape_Stage(probe)
	case "models.StructureDataShape", "StructureDataShape":
		updateStageSetTable_StructureDataShape_Stage(probe)
	case "models.StructurePartShape", "StructurePartShape":
		updateStageSetTable_StructurePartShape_Stage(probe)
	case "models.StructureSystemShape", "StructureSystemShape":
		updateStageSetTable_StructureSystemShape_Stage(probe)
	case "structure.AllocatedResourceShape":
		updateStageSetTable_AllocatedResourceShape_StructureStage(probe)
	case "structure.AllocatedSystemShape":
		updateStageSetTable_AllocatedSystemShape_StructureStage(probe)
	case "structure.ControlFlow":
		updateStageSetTable_ControlFlow_StructureStage(probe)
	case "structure.ControlFlowShape":
		updateStageSetTable_ControlFlowShape_StructureStage(probe)
	case "structure.ControlPointShape":
		updateStageSetTable_ControlPointShape_StructureStage(probe)
	case "structure.Data":
		updateStageSetTable_Data_StructureStage(probe)
	case "structure.DataFlow":
		updateStageSetTable_DataFlow_StructureStage(probe)
	case "structure.DataFlowShape":
		updateStageSetTable_DataFlowShape_StructureStage(probe)
	case "structure.DataShape":
		updateStageSetTable_DataShape_StructureStage(probe)
	case "structure.DiagramLayerState":
		updateStageSetTable_DiagramLayerState_StructureStage(probe)
	case "structure.DiagramStructure":
		updateStageSetTable_DiagramStructure_StructureStage(probe)
	case "structure.ExternalPartShape":
		updateStageSetTable_ExternalPartShape_StructureStage(probe)
	case "structure.LayerDefinition":
		updateStageSetTable_LayerDefinition_StructureStage(probe)
	case "structure.Library":
		updateStageSetTable_Library_StructureStage(probe)
	case "structure.Note":
		updateStageSetTable_Note_StructureStage(probe)
	case "structure.NoteDataFlowShape":
		updateStageSetTable_NoteDataFlowShape_StructureStage(probe)
	case "structure.NotePartShape":
		updateStageSetTable_NotePartShape_StructureStage(probe)
	case "structure.NotePortShape":
		updateStageSetTable_NotePortShape_StructureStage(probe)
	case "structure.NoteShape":
		updateStageSetTable_NoteShape_StructureStage(probe)
	case "structure.Part":
		updateStageSetTable_Part_StructureStage(probe)
	case "structure.PartAnchoredPath":
		updateStageSetTable_PartAnchoredPath_StructureStage(probe)
	case "structure.PartShape":
		updateStageSetTable_PartShape_StructureStage(probe)
	case "structure.Port":
		updateStageSetTable_Port_StructureStage(probe)
	case "structure.PortShape":
		updateStageSetTable_PortShape_StructureStage(probe)
	case "structure.Protocol":
		updateStageSetTable_Protocol_StructureStage(probe)
	case "structure.ProtocolLayer":
		updateStageSetTable_ProtocolLayer_StructureStage(probe)
	case "structure.ProtocolLayerShape":
		updateStageSetTable_ProtocolLayerShape_StructureStage(probe)
	case "structure.ProtocolShape":
		updateStageSetTable_ProtocolShape_StructureStage(probe)
	case "structure.Resource":
		updateStageSetTable_Resource_StructureStage(probe)
	case "structure.SemanticTag":
		updateStageSetTable_SemanticTag_StructureStage(probe)
	case "structure.System":
		updateStageSetTable_System_StructureStage(probe)
	case "structure.SystemShape":
		updateStageSetTable_SystemShape_StructureStage(probe)
	case "process.AllocatedProcessShape":
		updateStageSetTable_AllocatedProcessShape_ProcessStage(probe)
	case "process.AllocatedResourceShape":
		updateStageSetTable_AllocatedResourceShape_ProcessStage(probe)
	case "process.ControlFlow":
		updateStageSetTable_ControlFlow_ProcessStage(probe)
	case "process.ControlFlowShape":
		updateStageSetTable_ControlFlowShape_ProcessStage(probe)
	case "process.Data":
		updateStageSetTable_Data_ProcessStage(probe)
	case "process.DataFlow":
		updateStageSetTable_DataFlow_ProcessStage(probe)
	case "process.DataFlowShape":
		updateStageSetTable_DataFlowShape_ProcessStage(probe)
	case "process.DataShape":
		updateStageSetTable_DataShape_ProcessStage(probe)
	case "process.DataStore":
		updateStageSetTable_DataStore_ProcessStage(probe)
	case "process.DataStoreShape":
		updateStageSetTable_DataStoreShape_ProcessStage(probe)
	case "process.DiagramProcess":
		updateStageSetTable_DiagramProcess_ProcessStage(probe)
	case "process.ExternalParticipant":
		updateStageSetTable_ExternalParticipant_ProcessStage(probe)
	case "process.ExternalParticipantShape":
		updateStageSetTable_ExternalParticipantShape_ProcessStage(probe)
	case "process.Library":
		updateStageSetTable_Library_ProcessStage(probe)
	case "process.Note":
		updateStageSetTable_Note_ProcessStage(probe)
	case "process.NoteControlFlowShape":
		updateStageSetTable_NoteControlFlowShape_ProcessStage(probe)
	case "process.NoteDataFlowShape":
		updateStageSetTable_NoteDataFlowShape_ProcessStage(probe)
	case "process.NoteShape":
		updateStageSetTable_NoteShape_ProcessStage(probe)
	case "process.NoteTaskShape":
		updateStageSetTable_NoteTaskShape_ProcessStage(probe)
	case "process.Participant":
		updateStageSetTable_Participant_ProcessStage(probe)
	case "process.ParticipantShape":
		updateStageSetTable_ParticipantShape_ProcessStage(probe)
	case "process.Process":
		updateStageSetTable_Process_ProcessStage(probe)
	case "process.ProcessShape":
		updateStageSetTable_ProcessShape_ProcessStage(probe)
	case "process.Resource":
		updateStageSetTable_Resource_ProcessStage(probe)
	case "process.Task":
		updateStageSetTable_Task_ProcessStage(probe)
	case "process.TaskShape":
		updateStageSetTable_TaskShape_ProcessStage(probe)
	}
}

func (probe *Probe) UpdateAndCommitNotificationTable() {
	probe.notificationTableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = TableName
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true
	tbl.HasCheckableRows = false
	tbl.HasSaveButton = false

	notificationsResetButton := &table_models.Button{
		Name:            "NotificationsResetButton",
		Icon:            string(tree_buttons.BUTTON_playlist_remove),
		HasToolTip:      true,
		ToolTipText:     "Reset notification table",
		ToolTipPosition: table_models.Below,
		OnClick: func() {
			probe.ResetNotifications()
		},
	}
	tbl.Buttons = append(tbl.Buttons, notificationsResetButton)

	notificationsDownloadCSVButton := &table_models.Button{
		Name:            "NotificationsDownloadCSVButton",
		Icon:            string(tree_buttons.BUTTON_download),
		HasToolTip:      true,
		ToolTipText:     "Download notifications as CSV",
		ToolTipPosition: table_models.Below,
		OnClick: func() {
			probe.DownloadNotificationsCSV()
		},
	}
	tbl.Buttons = append(tbl.Buttons, notificationsDownloadCSVButton)

	column := new(table_models.DisplayedColumn)
	column.Name = "Date"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, column)

	column = new(table_models.DisplayedColumn)
	column.Name = "Message"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, column)

	sort.Slice(probe.notification, func(i, j int) bool {
		return probe.notification[i].Date.After(probe.notification[j].Date)
	})

	for _, notification := range probe.notification {
		row := new(table_models.Row)
		tbl.Rows = append(tbl.Rows, row)

		{
			cell := new(table_models.Cell)
			cellString := new(table_models.CellString)
			cell.CellString = cellString
			cellString.Value = notification.Date.Format(time.StampMicro)
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := new(table_models.Cell)
			cellString := new(table_models.CellString)
			cell.CellString = cellString
			cellString.Value = notification.Message
			row.Cells = append(row.Cells, cell)
		}
	}

	probe.notificationTableStage.StageBranch(tbl)
	probe.notificationTableStage.Commit()
}

func updateStageSetTable_DataCorrespondence_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.DataCorrespondence"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MappingKind"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TransformationRule"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcessDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StructureDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DataCorrespondenceShape) -> DataCorrespondence"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> DataCorrespondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> DataCorrespondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> DataCorrespondencesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.DataCorrespondence]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataCorrespondence_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MappingKind"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.MappingKind)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TransformationRule"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.TransformationRule)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcessDatas"}
			var names []string
			for _, elem := range structInstance.ProcessDatas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StructureDatas"}
			var names []string
			for _, elem := range structInstance.StructureDatas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DataCorrespondenceShape) -> DataCorrespondence"}
			var refNames []string
			for src := range probe.stageOfInterest.DataCorrespondenceShapes {
				if src.DataCorrespondence == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> DataCorrespondences"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.DataCorrespondences {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> DataCorrespondences"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.DataCorrespondences {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> DataCorrespondencesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.DataCorrespondencesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataCorrespondenceShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.DataCorrespondenceShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataCorrespondence"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> DataCorrespondence_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.DataCorrespondenceShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataCorrespondenceShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataCorrespondence"}
			val := ""
			if structInstance.DataCorrespondence != nil {
				val = structInstance.DataCorrespondence.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> DataCorrespondence_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.DataCorrespondence_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DiagramArchi_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.DiagramArchi"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsEditable_"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsShowPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsInAutoLayoutMode"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DefaultBoxWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DefaultBoxHeigth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourceAllocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourceAllocation_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataCorrespondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataCorrespondence_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcessParticipant_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcessResource_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcessData_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StructureSystem_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StructurePart_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StructureData_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcessElementsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsResourceAllocationsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataCorrespondencesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStructureElementsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> Diagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> DiagramsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramArchi_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsEditable_"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsEditable_}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsShowPrefix"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsShowPrefix}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsInAutoLayoutMode"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsInAutoLayoutMode}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DefaultBoxWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DefaultBoxWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DefaultBoxHeigth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DefaultBoxHeigth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourceAllocations"}
			var names []string
			for _, elem := range structInstance.ResourceAllocations {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourceAllocation_Shapes"}
			var names []string
			for _, elem := range structInstance.ResourceAllocation_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataCorrespondences"}
			var names []string
			for _, elem := range structInstance.DataCorrespondences {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataCorrespondence_Shapes"}
			var names []string
			for _, elem := range structInstance.DataCorrespondence_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcessParticipant_Shapes"}
			var names []string
			for _, elem := range structInstance.ProcessParticipant_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcessResource_Shapes"}
			var names []string
			for _, elem := range structInstance.ProcessResource_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcessData_Shapes"}
			var names []string
			for _, elem := range structInstance.ProcessData_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StructureSystem_Shapes"}
			var names []string
			for _, elem := range structInstance.StructureSystem_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StructurePart_Shapes"}
			var names []string
			for _, elem := range structInstance.StructurePart_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StructureData_Shapes"}
			var names []string
			for _, elem := range structInstance.StructureData_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcessElementsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcessElementsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsResourceAllocationsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsResourceAllocationsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataCorrespondencesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataCorrespondencesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStructureElementsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStructureElementsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> Diagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.Diagrams {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> DiagramsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.DiagramsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Library_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Library"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibraries"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourceAllocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataCorrespondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Diagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsRootLibrary"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbPixPerCharacter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LogoSVGFile"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubLibrariesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibrariesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsResourceAllocationsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourceAllocationsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataCorrespondencesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataCorrespondencesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DiagramsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStructureToProcessNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcessToStructureNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> SubLibraries"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> SubLibrariesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Library]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Library_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubLibraries"}
			var names []string
			for _, elem := range structInstance.SubLibraries {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourceAllocations"}
			var names []string
			for _, elem := range structInstance.ResourceAllocations {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataCorrespondences"}
			var names []string
			for _, elem := range structInstance.DataCorrespondences {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Diagrams"}
			var names []string
			for _, elem := range structInstance.Diagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsRootLibrary"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsRootLibrary}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbPixPerCharacter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.NbPixPerCharacter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LogoSVGFile"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.LogoSVGFile)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubLibrariesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubLibrariesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubLibrariesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.SubLibrariesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsResourceAllocationsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsResourceAllocationsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourceAllocationsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ResourceAllocationsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataCorrespondencesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataCorrespondencesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataCorrespondencesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataCorrespondencesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DiagramsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DiagramsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStructureToProcessNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStructureToProcessNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcessToStructureNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcessToStructureNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> SubLibraries"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.SubLibraries {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> SubLibrariesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProcessDataShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ProcessDataShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> ProcessData_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ProcessDataShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessDataShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Data"}
			val := ""
			if structInstance.Data != nil {
				val = structInstance.Data.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> ProcessData_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ProcessData_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProcessParticipantShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ProcessParticipantShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Participant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> ProcessParticipant_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ProcessParticipantShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessParticipantShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Participant"}
			val := ""
			if structInstance.Participant != nil {
				val = structInstance.Participant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> ProcessParticipant_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ProcessParticipant_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProcessResourceShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ProcessResourceShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Resource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> ProcessResource_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ProcessResourceShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessResourceShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Resource"}
			val := ""
			if structInstance.Resource != nil {
				val = structInstance.Resource.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> ProcessResource_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ProcessResource_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ResourceAllocation_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ResourceAllocation"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Role"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rationale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcessParticipants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcessResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StructureSystems"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StructureParts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> ResourceAllocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> ResourceAllocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> ResourceAllocationsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ResourceAllocationShape) -> ResourceAllocation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ResourceAllocation]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ResourceAllocation_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Role"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Role)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rationale"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Rationale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcessParticipants"}
			var names []string
			for _, elem := range structInstance.ProcessParticipants {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcessResources"}
			var names []string
			for _, elem := range structInstance.ProcessResources {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StructureSystems"}
			var names []string
			for _, elem := range structInstance.StructureSystems {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StructureParts"}
			var names []string
			for _, elem := range structInstance.StructureParts {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> ResourceAllocations"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ResourceAllocations {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> ResourceAllocations"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.ResourceAllocations {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> ResourceAllocationsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.ResourceAllocationsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ResourceAllocationShape) -> ResourceAllocation"}
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocationShapes {
				if src.ResourceAllocation == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ResourceAllocationShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ResourceAllocationShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourceAllocation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> ResourceAllocation_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ResourceAllocationShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ResourceAllocationShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourceAllocation"}
			val := ""
			if structInstance.ResourceAllocation != nil {
				val = structInstance.ResourceAllocation.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> ResourceAllocation_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ResourceAllocation_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_StructureDataShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.StructureDataShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> StructureData_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.StructureDataShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StructureDataShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Data"}
			val := ""
			if structInstance.Data != nil {
				val = structInstance.Data.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> StructureData_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.StructureData_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_StructurePartShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.StructurePartShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> StructurePart_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.StructurePartShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StructurePartShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part"}
			val := ""
			if structInstance.Part != nil {
				val = structInstance.Part.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> StructurePart_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.StructurePart_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_StructureSystemShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.StructureSystemShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "System"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLayoutDirectionDifferent"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DiagramArchi) -> StructureSystem_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.StructureSystemShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StructureSystemShape_Stage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "System"}
			val := ""
			if structInstance.System != nil {
				val = structInstance.System.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLayoutDirectionDifferent"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLayoutDirectionDifferent}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DiagramArchi) -> StructureSystem_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.StructureSystem_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_AllocatedResourceShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.AllocatedResourceShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Resource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> AllocatedResourceShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.AllocatedResourceShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_AllocatedResourceShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part"}
			val := ""
			if structInstance.Part != nil {
				val = structInstance.Part.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Resource"}
			val := ""
			if structInstance.Resource != nil {
				val = structInstance.Resource.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> AllocatedResourceShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedResourceShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_AllocatedSystemShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.AllocatedSystemShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "System"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> AllocatedSystemShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.AllocatedSystemShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_AllocatedSystemShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part"}
			val := ""
			if structInstance.Part != nil {
				val = structInstance.Part.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "System"}
			val := ""
			if structInstance.System != nil {
				val = structInstance.System.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> AllocatedSystemShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedSystemShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ControlFlow_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ControlFlow"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Start"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "End"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ControlFlowShape) -> ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> ControlFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PartShape) -> ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ControlFlow_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Start"}
			val := ""
			if structInstance.Start != nil {
				val = structInstance.Start.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "End"}
			val := ""
			if structInstance.End != nil {
				val = structInstance.End.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ControlFlowShape) -> ControlFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlowShapes {
				if src.ControlFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ControlFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> ControlFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.ControlFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PartShape) -> ControlFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ControlFlowShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ControlFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ControlFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ControlFlowShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlow"}
			val := ""
			if structInstance.ControlFlow != nil {
				val = structInstance.ControlFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParentPartShape"}
			val := ""
			if structInstance.ParentPartShape != nil {
				val = structInstance.ParentPartShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ControlFlow_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ControlFlow_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ControlPointShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ControlPointShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X_Relative"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y_Relative"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStartShapeTheClosestShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlowShape) -> ControlPointShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlPointShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ControlPointShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X_Relative"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X_Relative)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y_Relative"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y_Relative)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStartShapeTheClosestShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStartShapeTheClosestShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlowShape) -> ControlPointShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				for _, target := range src.ControlPointShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Data_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Data"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG_Path"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "InverseAppliedScaling"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IF_to_data_correspondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DataCorrespondence) -> StructureDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.StructureDataShape) -> Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Data) -> SubDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlow) -> Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataShape) -> Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Data_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubDatas"}
			var names []string
			for _, elem := range structInstance.SubDatas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG_Path"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG_Path)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "InverseAppliedScaling"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.InverseAppliedScaling)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IF_to_data_correspondences"}
			var names []string
			for _, rawElem := range structInstance.IF_to_data_correspondences {
				if inst, ok := structure.GongUnwrapInterface(rawElem); ok {
					names = append(names, inst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DataCorrespondence) -> StructureDatas"}
			var refNames []string
			for src := range probe.stageOfInterest.DataCorrespondences {
				for _, target := range src.StructureDatas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.StructureDataShape) -> Data"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureDataShapes {
				if src.Data == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Data) -> SubDatas"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Datas {
				for _, target := range src.SubDatas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlow) -> Datas"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				for _, target := range src.Datas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataShape) -> Data"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataShapes {
				if src.Data == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> DatasWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootDatas"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootDatas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> DatasWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataFlow_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.DataFlow"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartPort"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndPort"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartExternalPart"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndExternalPart"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Protocol"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Direction"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProtocolNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Type"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlowShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> DataFlowsWhoseDataNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> DataFlowsWhoseProtocolNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootDataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Note) -> DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NoteDataFlowShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PartShape) -> DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ProtocolLayerShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ProtocolShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataFlow_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartPort"}
			val := ""
			if structInstance.StartPort != nil {
				val = structInstance.StartPort.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndPort"}
			val := ""
			if structInstance.EndPort != nil {
				val = structInstance.EndPort.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartExternalPart"}
			val := ""
			if structInstance.StartExternalPart != nil {
				val = structInstance.StartExternalPart.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndExternalPart"}
			val := ""
			if structInstance.EndExternalPart != nil {
				val = structInstance.EndExternalPart.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Datas"}
			var names []string
			for _, elem := range structInstance.Datas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Protocol"}
			val := ""
			if structInstance.Protocol != nil {
				val = structInstance.Protocol.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Direction"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Direction)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProtocolNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProtocolNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Type"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Type)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlowShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> DataFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> DataFlowsWhoseDataNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlowsWhoseDataNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> DataFlowsWhoseProtocolNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlowsWhoseProtocolNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootDataFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootDataFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> DataFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Note) -> DataFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Notes {
				for _, target := range src.DataFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NoteDataFlowShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NoteDataFlowShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PartShape) -> DataFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ProtocolLayerShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolLayerShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ProtocolShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> DataFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.DataFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataFlowShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.DataFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartPortShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndPortShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProtocolNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsOrthogonal"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlPointShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataShape) -> DataFlowShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> DataFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ProtocolLayerShape) -> DataFlowShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ProtocolShape) -> DataFlowShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataFlowShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParentPartShape"}
			val := ""
			if structInstance.ParentPartShape != nil {
				val = structInstance.ParentPartShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartPortShape"}
			val := ""
			if structInstance.StartPortShape != nil {
				val = structInstance.StartPortShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndPortShape"}
			val := ""
			if structInstance.EndPortShape != nil {
				val = structInstance.EndPortShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProtocolNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProtocolNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsOrthogonal"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsOrthogonal}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlPointShapes"}
			var names []string
			for _, elem := range structInstance.ControlPointShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataShape) -> DataFlowShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataShapes {
				if src.DataFlowShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> DataFlow_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlow_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ProtocolLayerShape) -> DataFlowShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolLayerShapes {
				if src.DataFlowShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ProtocolShape) -> DataFlowShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolShapes {
				if src.DataFlowShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.DataShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> Data_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Data"}
			val := ""
			if structInstance.Data != nil {
				val = structInstance.Data.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowShape"}
			val := ""
			if structInstance.DataFlowShape != nil {
				val = structInstance.DataFlowShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> Data_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Data_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DiagramLayerState_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.DiagramLayerState"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DiagramStructure"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LayerDefinition"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramLayerState]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramLayerState_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DiagramStructure"}
			val := ""
			if structInstance.DiagramStructure != nil {
				val = structInstance.DiagramStructure.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LayerDefinition"}
			val := ""
			if structInstance.LayerDefinition != nil {
				val = structInstance.LayerDefinition.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DiagramStructure_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.DiagramStructure"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsEditable_"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsShowPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsShowPivotCorrespondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DefaultBoxWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DefaultBoxHeigth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsWithDiscretePorts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "System_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSystemsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SystemsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPartsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalPart_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExternalPartsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalPartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalPartsWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalPartsWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PortsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Port_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Data_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseDataNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Protocol_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProtocolLayer_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseProtocolNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedResourceShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedSystemesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedSystemShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsNotesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NotePortShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NotePartShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NoteDataFlowShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramLayerState) -> DiagramStructure"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> DiagramStructures"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> DiagramStructureWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramStructure_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsEditable_"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsEditable_}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsShowPrefix"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsShowPrefix}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsShowPivotCorrespondences"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsShowPivotCorrespondences}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DefaultBoxWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DefaultBoxWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DefaultBoxHeigth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DefaultBoxHeigth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsWithDiscretePorts"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsWithDiscretePorts}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "System_Shapes"}
			var names []string
			for _, elem := range structInstance.System_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSystemsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSystemsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SystemsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.SystemsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part_Shapes"}
			var names []string
			for _, elem := range structInstance.Part_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPartsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPartsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PartWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PartWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalPart_Shapes"}
			var names []string
			for _, elem := range structInstance.ExternalPart_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExternalPartsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExternalPartsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalPartWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalPartWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalPartsWhoseOutDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalPartsWhoseOutDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalPartsWhoseInDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalPartsWhoseInDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PortsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PortsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Port_Shapes"}
			var names []string
			for _, elem := range structInstance.Port_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ControlFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlow_Shapes"}
			var names []string
			for _, elem := range structInstance.ControlFlow_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow_Shapes"}
			var names []string
			for _, elem := range structInstance.DataFlow_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DatasWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DatasWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Data_Shapes"}
			var names []string
			for _, elem := range structInstance.Data_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseDataNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseDataNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Protocol_Shapes"}
			var names []string
			for _, elem := range structInstance.Protocol_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProtocolLayer_Shapes"}
			var names []string
			for _, elem := range structInstance.ProtocolLayer_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseProtocolNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseProtocolNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedResourcesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.AllocatedResourcesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedResourceShapes"}
			var names []string
			for _, elem := range structInstance.AllocatedResourceShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedSystemesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.AllocatedSystemesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedSystemShapes"}
			var names []string
			for _, elem := range structInstance.AllocatedSystemShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note_Shapes"}
			var names []string
			for _, elem := range structInstance.Note_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NotesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.NotesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsNotesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsNotesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NotePortShapes"}
			var names []string
			for _, elem := range structInstance.NotePortShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NotePartShapes"}
			var names []string
			for _, elem := range structInstance.NotePartShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NoteDataFlowShapes"}
			var names []string
			for _, elem := range structInstance.NoteDataFlowShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramLayerState) -> DiagramStructure"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramLayerStates {
				if src.DiagramStructure == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> DiagramStructures"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.DiagramStructures {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> DiagramStructureWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.DiagramStructureWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ExternalPartShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ExternalPartShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TailHeigth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ExternalPart_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ExternalPartShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ExternalPartShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part"}
			val := ""
			if structInstance.Part != nil {
				val = structInstance.Part.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TailHeigth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TailHeigth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ExternalPart_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPart_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_LayerDefinition_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.LayerDefinition"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Query"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramLayerState) -> LayerDefinition"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.LayerDefinition]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_LayerDefinition_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Query"}
			var names []string
			for _, elem := range structInstance.Query {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramLayerState) -> LayerDefinition"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramLayerStates {
				if src.LayerDefinition == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Library_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Library"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsRootLibrary"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPortAndDataFlowNamesAutoGenerated"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPortAndDataFlowProtocolConsistencyRelaxed"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibraries"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubLibrariesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibrariesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbPixPerCharacter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LogoSVGFile"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootSystemes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSystemesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SystemsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootDataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootProtocols"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProtocolsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProtocolsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootProtocolLayers"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProtocolLayersNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProtocolLayersWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsResourcesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PartsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootNotes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsNotesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpandedTmp"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> SubLibraries"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> SubLibrariesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Library_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsRootLibrary"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsRootLibrary}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPortAndDataFlowNamesAutoGenerated"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPortAndDataFlowNamesAutoGenerated}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPortAndDataFlowProtocolConsistencyRelaxed"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPortAndDataFlowProtocolConsistencyRelaxed}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubLibraries"}
			var names []string
			for _, elem := range structInstance.SubLibraries {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubLibrariesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubLibrariesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubLibrariesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.SubLibrariesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbPixPerCharacter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.NbPixPerCharacter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LogoSVGFile"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.LogoSVGFile)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootSystemes"}
			var names []string
			for _, elem := range structInstance.RootSystemes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSystemesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSystemesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SystemsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.SystemsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootDataFlows"}
			var names []string
			for _, elem := range structInstance.RootDataFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootDatas"}
			var names []string
			for _, elem := range structInstance.RootDatas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DatasWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DatasWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootProtocols"}
			var names []string
			for _, elem := range structInstance.RootProtocols {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProtocolsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProtocolsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProtocolsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ProtocolsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootProtocolLayers"}
			var names []string
			for _, elem := range structInstance.RootProtocolLayers {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProtocolLayersNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProtocolLayersNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProtocolLayersWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ProtocolLayersWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootResources"}
			var names []string
			for _, elem := range structInstance.RootResources {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsResourcesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsResourcesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourcesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ResourcesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PartsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PartsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootNotes"}
			var names []string
			for _, elem := range structInstance.RootNotes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsNotesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsNotesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NotesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.NotesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpandedTmp"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpandedTmp}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> SubLibraries"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.SubLibraries {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> SubLibrariesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Note_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Note"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPartsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Parts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPortsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Ports"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootNotes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NoteDataFlowShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NotePartShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NotePortShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NoteShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Note_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPartsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPartsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Parts"}
			var names []string
			for _, elem := range structInstance.Parts {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPortsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPortsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Ports"}
			var names []string
			for _, elem := range structInstance.Ports {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlows"}
			var names []string
			for _, elem := range structInstance.DataFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> NotesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootNotes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootNotes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> NotesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NoteDataFlowShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NoteDataFlowShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NotePartShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePartShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NotePortShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePortShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NoteShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NoteShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NoteDataFlowShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.NoteDataFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> NoteDataFlowShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NoteDataFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NoteDataFlowShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> NoteDataFlowShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NoteDataFlowShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NotePartShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.NotePartShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> NotePartShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NotePartShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NotePartShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part"}
			val := ""
			if structInstance.Part != nil {
				val = structInstance.Part.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> NotePartShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NotePartShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NotePortShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.NotePortShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Port"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> NotePortShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NotePortShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NotePortShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Port"}
			val := ""
			if structInstance.Port != nil {
				val = structInstance.Port.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> NotePortShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NotePortShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NoteShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.NoteShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> Note_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NoteShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NoteShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> Note_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Note_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Part_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Part"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Ports"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Type"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsControlFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PortWhoseOutControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PortWhoseInControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PortWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PortWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PartAnchoredPath"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPortsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTypePartsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTypeDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IF_to_allocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ResourceAllocation) -> StructureParts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.StructurePartShape) -> Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.AllocatedResourceShape) -> Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.AllocatedSystemShape) -> Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlow) -> StartExternalPart"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlow) -> EndExternalPart"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> PartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ExternalPartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ExternalPartsWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ExternalPartsWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ExternalPartShape) -> Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> PartsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Note) -> Parts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NotePartShape) -> Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PartShape) -> Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PartShape) -> SubPartsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.SemanticTag) -> Parts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> Parts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> PartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> ExternalParts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> ExternalPartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Part_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Ports"}
			var names []string
			for _, elem := range structInstance.Ports {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Type"}
			val := ""
			if structInstance.Type != nil {
				val = structInstance.Type.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsControlFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsControlFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlows"}
			var names []string
			for _, elem := range structInstance.ControlFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PortWhoseOutControlFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PortWhoseOutControlFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PortWhoseInControlFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PortWhoseInControlFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PortWhoseOutDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PortWhoseOutDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PortWhoseInDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PortWhoseInDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PartAnchoredPath"}
			var names []string
			for _, elem := range structInstance.PartAnchoredPath {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPortsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPortsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTypePartsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTypePartsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTypeDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTypeDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IF_to_allocations"}
			var names []string
			for _, rawElem := range structInstance.IF_to_allocations {
				if inst, ok := structure.GongUnwrapInterface(rawElem); ok {
					names = append(names, inst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ResourceAllocation) -> StructureParts"}
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.StructureParts {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.StructurePartShape) -> Part"}
			var refNames []string
			for src := range probe.stageOfInterest.StructurePartShapes {
				if src.Part == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.AllocatedResourceShape) -> Part"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedResourceShapes {
				if src.Part == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.AllocatedSystemShape) -> Part"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedSystemShapes {
				if src.Part == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlow) -> StartExternalPart"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.StartExternalPart == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlow) -> EndExternalPart"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.EndExternalPart == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> PartWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.PartWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ExternalPartWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPartWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ExternalPartsWhoseOutDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPartsWhoseOutDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ExternalPartsWhoseInDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPartsWhoseInDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ExternalPartShape) -> Part"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ExternalPartShapes {
				if src.Part == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> PartsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.PartsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Note) -> Parts"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Notes {
				for _, target := range src.Parts {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NotePartShape) -> Part"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePartShapes {
				if src.Part == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PartShape) -> Part"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				if src.Part == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PartShape) -> SubPartsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.SubPartsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.SemanticTag) -> Parts"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.SemanticTags {
				for _, target := range src.Parts {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> Parts"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.Parts {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> PartWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.PartWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> ExternalParts"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.ExternalParts {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> ExternalPartWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.ExternalPartWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_PartAnchoredPath_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.PartAnchoredPath"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Definition"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X_Offset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y_Offset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RectAnchorType"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ScalePropotionnally"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AppliedScaling"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArrayWhenSelected"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transform"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> PartAnchoredPath"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartAnchoredPath]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_PartAnchoredPath_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Definition"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Definition)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X_Offset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X_Offset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y_Offset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y_Offset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RectAnchorType"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.RectAnchorType)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ScalePropotionnally"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ScalePropotionnally}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AppliedScaling"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.AppliedScaling)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArrayWhenSelected"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArrayWhenSelected)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transform"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Transform)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> PartAnchoredPath"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PartAnchoredPath {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_PartShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.PartShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Part"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPortsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsControlFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTypePartsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTypeDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubPartsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PortsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ControlFlowShape) -> ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlowShape) -> ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> Part_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PartShape) -> ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PortShape) -> ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_PartShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Part"}
			val := ""
			if structInstance.Part != nil {
				val = structInstance.Part.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParentPartShape"}
			val := ""
			if structInstance.ParentPartShape != nil {
				val = structInstance.ParentPartShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPortsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPortsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsControlFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsControlFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTypePartsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTypePartsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTypeDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTypeDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubPartsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.SubPartsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PortsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PortsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ControlFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ControlFlowShape) -> ParentPartShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlowShapes {
				if src.ParentPartShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlowShape) -> ParentPartShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.ParentPartShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> Part_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Part_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PartShape) -> ParentPartShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				if src.ParentPartShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PortShape) -> ParentPartShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PortShapes {
				if src.ParentPartShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Port_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Port"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Protocol"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ControlFlow) -> Start"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ControlFlow) -> End"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlow) -> StartPort"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlow) -> EndPort"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> PortsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Note) -> Ports"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.NotePortShape) -> Port"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> Ports"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> PortWhoseOutControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> PortWhoseInControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> PortWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> PortWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PartShape) -> PortsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.PortShape) -> Port"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Port_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Protocol"}
			val := ""
			if structInstance.Protocol != nil {
				val = structInstance.Protocol.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ControlFlow) -> Start"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlows {
				if src.Start == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ControlFlow) -> End"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlows {
				if src.End == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlow) -> StartPort"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.StartPort == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlow) -> EndPort"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.EndPort == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> PortsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.PortsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Note) -> Ports"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Notes {
				for _, target := range src.Ports {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.NotePortShape) -> Port"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePortShapes {
				if src.Port == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> Ports"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.Ports {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> PortWhoseOutControlFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseOutControlFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> PortWhoseInControlFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseInControlFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> PortWhoseOutDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseOutDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> PortWhoseInDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseInDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PartShape) -> PortsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.PortsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.PortShape) -> Port"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PortShapes {
				if src.Port == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_PortShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.PortShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Port"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParentPartShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlowShape) -> StartPortShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlowShape) -> EndPortShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> Port_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PortShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_PortShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Port"}
			val := ""
			if structInstance.Port != nil {
				val = structInstance.Port.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParentPartShape"}
			val := ""
			if structInstance.ParentPartShape != nil {
				val = structInstance.ParentPartShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlowShape) -> StartPortShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.StartPortShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlowShape) -> EndPortShape"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.EndPortShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> Port_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Port_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Protocol_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Protocol"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProtocolLayers"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProtocolLayersNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DataFlow) -> Protocol"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootProtocols"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> ProtocolsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Port) -> Protocol"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ProtocolShape) -> Protocol"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Protocol]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Protocol_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProtocolLayers"}
			var names []string
			for _, elem := range structInstance.ProtocolLayers {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProtocolLayersNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProtocolLayersNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DataFlow) -> Protocol"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.Protocol == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootProtocols"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootProtocols {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> ProtocolsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.ProtocolsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Port) -> Protocol"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Ports {
				if src.Protocol == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ProtocolShape) -> Protocol"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolShapes {
				if src.Protocol == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProtocolLayer_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ProtocolLayer"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootProtocolLayers"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> ProtocolLayersWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Protocol) -> ProtocolLayers"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.ProtocolLayerShape) -> ProtocolLayer"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProtocolLayer_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootProtocolLayers"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootProtocolLayers {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> ProtocolLayersWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.ProtocolLayersWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Protocol) -> ProtocolLayers"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Protocols {
				for _, target := range src.ProtocolLayers {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.ProtocolLayerShape) -> ProtocolLayer"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolLayerShapes {
				if src.ProtocolLayer == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProtocolLayerShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ProtocolLayerShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProtocolLayer"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> ProtocolLayer_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayerShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProtocolLayerShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProtocolLayer"}
			val := ""
			if structInstance.ProtocolLayer != nil {
				val = structInstance.ProtocolLayer.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowShape"}
			val := ""
			if structInstance.DataFlowShape != nil {
				val = structInstance.DataFlowShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> ProtocolLayer_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ProtocolLayer_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProtocolShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.ProtocolShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Protocol"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> Protocol_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProtocolShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Protocol"}
			val := ""
			if structInstance.Protocol != nil {
				val = structInstance.Protocol.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowShape"}
			val := ""
			if structInstance.DataFlowShape != nil {
				val = structInstance.DataFlowShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> Protocol_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Protocol_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Resource_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.Resource"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG_Path"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "InverseAppliedScaling"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.AllocatedResourceShape) -> Resource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> AllocatedResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> ResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Resource_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG_Path"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG_Path)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "InverseAppliedScaling"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.InverseAppliedScaling)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.AllocatedResourceShape) -> Resource"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedResourceShapes {
				if src.Resource == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> AllocatedResourcesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedResourcesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootResources"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootResources {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> ResourcesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.ResourcesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_SemanticTag_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.SemanticTag"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Parts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.LayerDefinition) -> Query"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SemanticTag]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_SemanticTag_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Parts"}
			var names []string
			for _, elem := range structInstance.Parts {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.LayerDefinition) -> Query"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.LayerDefinitions {
				for _, target := range src.Query {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_System_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.System"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG_Path"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "InverseAppliedScaling"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DiagramStructures"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DiagramStructureWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubSystemNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubSystemes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Parts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalPartWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IF_to_allocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ResourceAllocation) -> StructureSystems"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.StructureSystemShape) -> System"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.AllocatedSystemShape) -> System"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> SystemsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> AllocatedSystemesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> RootSystemes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Library) -> SystemsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.Part) -> Type"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.System) -> SubSystemes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.SystemShape) -> System"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_System_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG_Path"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG_Path)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "InverseAppliedScaling"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.InverseAppliedScaling)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DiagramStructures"}
			var names []string
			for _, elem := range structInstance.DiagramStructures {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DiagramStructureWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DiagramStructureWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubSystemNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubSystemNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubSystemes"}
			var names []string
			for _, elem := range structInstance.SubSystemes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Parts"}
			var names []string
			for _, elem := range structInstance.Parts {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PartWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.PartWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlows"}
			var names []string
			for _, elem := range structInstance.DataFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParts"}
			var names []string
			for _, elem := range structInstance.ExternalParts {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalPartWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalPartWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IF_to_allocations"}
			var names []string
			for _, rawElem := range structInstance.IF_to_allocations {
				if inst, ok := structure.GongUnwrapInterface(rawElem); ok {
					names = append(names, inst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ResourceAllocation) -> StructureSystems"}
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.StructureSystems {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.StructureSystemShape) -> System"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureSystemShapes {
				if src.System == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.AllocatedSystemShape) -> System"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedSystemShapes {
				if src.System == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> SystemsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.SystemsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> AllocatedSystemesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedSystemesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> RootSystemes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootSystemes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Library) -> SystemsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.SystemsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.Part) -> Type"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				if src.Type == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.System) -> SubSystemes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.SubSystemes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.SystemShape) -> System"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.SystemShapes {
				if src.System == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_SystemShape_StructureStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "structure.SystemShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "System"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(structure.DiagramStructure) -> System_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SystemShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StructureStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.StructureStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_SystemShape_StructureStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "System"}
			val := ""
			if structInstance.System != nil {
				val = structInstance.System.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(structure.DiagramStructure) -> System_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.System_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_AllocatedProcessShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.AllocatedProcessShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Process"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> AllocatedProcessShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.AllocatedProcessShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_AllocatedProcessShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipant"}
			val := ""
			if structInstance.ExternalParticipant != nil {
				val = structInstance.ExternalParticipant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Process"}
			val := ""
			if structInstance.Process != nil {
				val = structInstance.Process.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> AllocatedProcessShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedProcessShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_AllocatedResourceShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.AllocatedResourceShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Participant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Resource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> AllocatedResourceShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.AllocatedResourceShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_AllocatedResourceShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Participant"}
			val := ""
			if structInstance.Participant != nil {
				val = structInstance.Participant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipant"}
			val := ""
			if structInstance.ExternalParticipant != nil {
				val = structInstance.ExternalParticipant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Resource"}
			val := ""
			if structInstance.Resource != nil {
				val = structInstance.Resource.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> AllocatedResourceShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedResourceShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ControlFlow_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.ControlFlow"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Guard"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Start"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "End"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ControlFlowShape) -> ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataShape) -> ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ControlFlowsWhoseDataNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Note) -> ControlFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteControlFlowShape) -> ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> ControlFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ControlFlow_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Datas"}
			var names []string
			for _, elem := range structInstance.Datas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Guard"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Guard)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Start"}
			val := ""
			if structInstance.Start != nil {
				val = structInstance.Start.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "End"}
			val := ""
			if structInstance.End != nil {
				val = structInstance.End.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ControlFlowShape) -> ControlFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlowShapes {
				if src.ControlFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataShape) -> ControlFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataShapes {
				if src.ControlFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ControlFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ControlFlowsWhoseDataNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ControlFlowsWhoseDataNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> ControlFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Note) -> ControlFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Notes {
				for _, target := range src.ControlFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteControlFlowShape) -> ControlFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteControlFlowShapes {
				if src.ControlFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> ControlFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.ControlFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ControlFlowShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.ControlFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ControlFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ControlFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlow"}
			val := ""
			if structInstance.ControlFlow != nil {
				val = structInstance.ControlFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ControlFlow_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ControlFlow_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Data_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Data"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSVG48x48"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IF_to_data_correspondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.DataCorrespondence) -> ProcessDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ProcessDataShape) -> Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ControlFlow) -> Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Data) -> SubDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataShape) -> Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataStore) -> Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> RootDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Data_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubDatas"}
			var names []string
			for _, elem := range structInstance.SubDatas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSVG48x48"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSVG48x48}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IF_to_data_correspondences"}
			var names []string
			for _, rawElem := range structInstance.IF_to_data_correspondences {
				if inst, ok := process.GongUnwrapInterface(rawElem); ok {
					names = append(names, inst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.DataCorrespondence) -> ProcessDatas"}
			var refNames []string
			for src := range probe.stageOfInterest.DataCorrespondences {
				for _, target := range src.ProcessDatas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ProcessDataShape) -> Data"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessDataShapes {
				if src.Data == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ControlFlow) -> Datas"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlows {
				for _, target := range src.Datas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Data) -> SubDatas"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Datas {
				for _, target := range src.SubDatas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> Datas"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				for _, target := range src.Datas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataShape) -> Data"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataShapes {
				if src.Data == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataStore) -> Datas"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataStores {
				for _, target := range src.Datas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DatasWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> RootDatas"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootDatas {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> DatasWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataFlow_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.DataFlow"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Direction"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Type"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartTask"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndTask"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartDataStore"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndDataStore"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlowShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataFlowsWhoseDataNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> RootDataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Note) -> DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteDataFlowShape) -> DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataFlow_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Datas"}
			var names []string
			for _, elem := range structInstance.Datas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Direction"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Direction)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Type"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Type)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartTask"}
			val := ""
			if structInstance.StartTask != nil {
				val = structInstance.StartTask.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndTask"}
			val := ""
			if structInstance.EndTask != nil {
				val = structInstance.EndTask.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartParticipant"}
			val := ""
			if structInstance.StartParticipant != nil {
				val = structInstance.StartParticipant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndParticipant"}
			val := ""
			if structInstance.EndParticipant != nil {
				val = structInstance.EndParticipant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartDataStore"}
			val := ""
			if structInstance.StartDataStore != nil {
				val = structInstance.StartDataStore.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndDataStore"}
			val := ""
			if structInstance.EndDataStore != nil {
				val = structInstance.EndDataStore.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlowShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlowShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataFlowsWhoseDataNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataFlowsWhoseDataNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> RootDataFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootDataFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> DataFlowsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Note) -> DataFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Notes {
				for _, target := range src.DataFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteDataFlowShape) -> DataFlow"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteDataFlowShapes {
				if src.DataFlow == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> DataFlows"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.DataFlows {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataFlowShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.DataFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataFlow_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataFlow_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.DataShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Data"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> Data_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Data"}
			val := ""
			if structInstance.Data != nil {
				val = structInstance.Data.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlow"}
			val := ""
			if structInstance.ControlFlow != nil {
				val = structInstance.ControlFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> Data_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Data_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataStore_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.DataStore"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubDataStores"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubDataStoresNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Datas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSVG48x48"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> StartDataStore"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> EndDataStore"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataStore) -> SubDataStores"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataStoreShape) -> DataStore"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataStoresWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataStoresWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataStoresWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> RootDataStores"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> DataStoresWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataStore_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubDataStores"}
			var names []string
			for _, elem := range structInstance.SubDataStores {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubDataStoresNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubDataStoresNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Datas"}
			var names []string
			for _, elem := range structInstance.Datas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSVG48x48"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSVG48x48}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> StartDataStore"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.StartDataStore == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> EndDataStore"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.EndDataStore == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataStore) -> SubDataStores"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataStores {
				for _, target := range src.SubDataStores {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataStoreShape) -> DataStore"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataStoreShapes {
				if src.DataStore == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataStoresWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStoresWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataStoresWhoseOutDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStoresWhoseOutDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataStoresWhoseInDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStoresWhoseInDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> RootDataStores"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootDataStores {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> DataStoresWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.DataStoresWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DataStoreShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.DataStoreShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataStore"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> DataStore_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStoreShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DataStoreShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataStore"}
			val := ""
			if structInstance.DataStore != nil {
				val = structInstance.DataStore.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> DataStore_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStore_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_DiagramProcess_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.DiagramProcess"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsEditable_"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsShowPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsShowPivotCorrespondences"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DefaultBoxWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DefaultBoxHeigth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Process_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcesssNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcesssWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Participant_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsParticipantsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipant_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExternalParticipantsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TasksWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Task_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Data_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseDataNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlowsWhoseDataNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataStore_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataStoresWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataStoresNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataStoresWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataStoresWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedResourceShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedProcessesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AllocatedProcessShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsNotesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NoteTaskShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NoteDataFlowShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NoteControlFlowShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> DiagramProcesss"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> DiagramProcessWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_DiagramProcess_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsEditable_"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsEditable_}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsShowPrefix"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsShowPrefix}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsShowPivotCorrespondences"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsShowPivotCorrespondences}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DefaultBoxWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DefaultBoxWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DefaultBoxHeigth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DefaultBoxHeigth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Process_Shapes"}
			var names []string
			for _, elem := range structInstance.Process_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcesssNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcesssNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcesssWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ProcesssWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Participant_Shapes"}
			var names []string
			for _, elem := range structInstance.Participant_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsParticipantsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsParticipantsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParticipantWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ParticipantWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipant_Shapes"}
			var names []string
			for _, elem := range structInstance.ExternalParticipant_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExternalParticipantsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExternalParticipantsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipantWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalParticipantWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TasksWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.TasksWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Task_Shapes"}
			var names []string
			for _, elem := range structInstance.Task_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ControlFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlow_Shapes"}
			var names []string
			for _, elem := range structInstance.ControlFlow_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow_Shapes"}
			var names []string
			for _, elem := range structInstance.DataFlow_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DatasWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DatasWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Data_Shapes"}
			var names []string
			for _, elem := range structInstance.Data_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseDataNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseDataNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlowsWhoseDataNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ControlFlowsWhoseDataNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataStore_Shapes"}
			var names []string
			for _, elem := range structInstance.DataStore_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataStoresWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataStoresWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataStoresNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataStoresNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataStoresWhoseOutDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataStoresWhoseOutDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataStoresWhoseInDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataStoresWhoseInDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedResourcesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.AllocatedResourcesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedResourceShapes"}
			var names []string
			for _, elem := range structInstance.AllocatedResourceShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedProcessesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.AllocatedProcessesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AllocatedProcessShapes"}
			var names []string
			for _, elem := range structInstance.AllocatedProcessShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note_Shapes"}
			var names []string
			for _, elem := range structInstance.Note_Shapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NotesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.NotesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsNotesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsNotesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NoteTaskShapes"}
			var names []string
			for _, elem := range structInstance.NoteTaskShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NoteDataFlowShapes"}
			var names []string
			for _, elem := range structInstance.NoteDataFlowShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NoteControlFlowShapes"}
			var names []string
			for _, elem := range structInstance.NoteControlFlowShapes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> DiagramProcesss"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.DiagramProcesss {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> DiagramProcessWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.DiagramProcessWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ExternalParticipant_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.ExternalParticipant"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcessResource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSVG48x48"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Resources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsResourcesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Processes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcessesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.AllocatedProcessShape) -> ExternalParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.AllocatedResourceShape) -> ExternalParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> StartParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> EndParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ExternalParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ExternalParticipantsWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ExternalParticipantShape) -> ExternalParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> ExternalParticipantsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> ExternalParticipants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> ExternalParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ExternalParticipant_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcessResource"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcessResource}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSVG48x48"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSVG48x48}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Resources"}
			var names []string
			for _, elem := range structInstance.Resources {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsResourcesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsResourcesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Processes"}
			var names []string
			for _, elem := range structInstance.Processes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcessesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcessesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.AllocatedProcessShape) -> ExternalParticipant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedProcessShapes {
				if src.ExternalParticipant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.AllocatedResourceShape) -> ExternalParticipant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedResourceShapes {
				if src.ExternalParticipant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> StartParticipant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.StartParticipant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> EndParticipant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.EndParticipant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ExternalParticipantWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipantWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ExternalParticipantsWhoseInDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ExternalParticipantShape) -> ExternalParticipant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ExternalParticipantShapes {
				if src.ExternalParticipant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> ExternalParticipantsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ExternalParticipantsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> ExternalParticipants"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.ExternalParticipants {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> ExternalParticipantWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.ExternalParticipantWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ExternalParticipantShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.ExternalParticipantShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TailHeigth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ExternalParticipant_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipantShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ExternalParticipantShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipant"}
			val := ""
			if structInstance.ExternalParticipant != nil {
				val = structInstance.ExternalParticipant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TailHeigth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TailHeigth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ExternalParticipant_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipant_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Library_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Library"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsRootLibrary"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibraries"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubLibrariesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibrariesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbPixPerCharacter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LogoSVGFile"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootProcesses"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcessesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProcesssWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootDataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlowsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootDatas"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDatasNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DatasWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootDataStores"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataStoresNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataStoresWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsResourcesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParticipantsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipantsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RootNotes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsNotesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpandedTmp"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> SubLibraries"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> SubLibrariesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Library_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsRootLibrary"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsRootLibrary}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubLibraries"}
			var names []string
			for _, elem := range structInstance.SubLibraries {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubLibrariesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubLibrariesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubLibrariesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.SubLibrariesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbPixPerCharacter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.NbPixPerCharacter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LogoSVGFile"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.LogoSVGFile)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootProcesses"}
			var names []string
			for _, elem := range structInstance.RootProcesses {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcessesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcessesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProcesssWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ProcesssWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootDataFlows"}
			var names []string
			for _, elem := range structInstance.RootDataFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlowsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ControlFlowsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootDatas"}
			var names []string
			for _, elem := range structInstance.RootDatas {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDatasNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDatasNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DatasWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DatasWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootDataStores"}
			var names []string
			for _, elem := range structInstance.RootDataStores {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataStoresNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataStoresNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataStoresWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DataStoresWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootResources"}
			var names []string
			for _, elem := range structInstance.RootResources {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsResourcesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsResourcesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ResourcesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ResourcesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParticipantsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ParticipantsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipantsWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalParticipantsWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RootNotes"}
			var names []string
			for _, elem := range structInstance.RootNotes {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsNotesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsNotesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NotesWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.NotesWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpandedTmp"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpandedTmp}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> SubLibraries"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.SubLibraries {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> SubLibrariesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Note_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Note"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTasksNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Tasks"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsControlFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> RootNotes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> NotesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteControlFlowShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteDataFlowShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteTaskShape) -> Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Note_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTasksNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTasksNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Tasks"}
			var names []string
			for _, elem := range structInstance.Tasks {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlows"}
			var names []string
			for _, elem := range structInstance.DataFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsControlFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsControlFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlows"}
			var names []string
			for _, elem := range structInstance.ControlFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> NotesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> RootNotes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootNotes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> NotesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteControlFlowShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteControlFlowShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteDataFlowShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteDataFlowShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteTaskShape) -> Note"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteTaskShapes {
				if src.Note == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NoteControlFlowShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.NoteControlFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> NoteControlFlowShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteControlFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NoteControlFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlow"}
			val := ""
			if structInstance.ControlFlow != nil {
				val = structInstance.ControlFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> NoteControlFlowShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NoteControlFlowShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NoteDataFlowShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.NoteDataFlowShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlow"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> NoteDataFlowShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteDataFlowShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NoteDataFlowShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlow"}
			val := ""
			if structInstance.DataFlow != nil {
				val = structInstance.DataFlow.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> NoteDataFlowShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NoteDataFlowShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NoteShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.NoteShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> Note_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NoteShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> Note_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Note_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_NoteTaskShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.NoteTaskShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Note"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Task"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StartOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "EndOrientation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CornerOffsetRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> NoteTaskShapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteTaskShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_NoteTaskShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Note"}
			val := ""
			if structInstance.Note != nil {
				val = structInstance.Note.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Task"}
			val := ""
			if structInstance.Task != nil {
				val = structInstance.Task.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StartRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.EndRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StartOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StartOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "EndOrientation"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.EndOrientation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CornerOffsetRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CornerOffsetRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> NoteTaskShapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NoteTaskShapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Participant_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Participant"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsProcessResource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSVG48x48"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Resources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsResourcesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTasksNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Tasks"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsControlFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ControlFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TaskWhoseOutControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TaskWhoseInControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TaskWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TaskWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IF_to_allocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ProcessParticipantShape) -> Participant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ResourceAllocation) -> ProcessParticipants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.AllocatedResourceShape) -> Participant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> ParticipantsWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ParticipantShape) -> Participant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> Participants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> ParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Participant_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsProcessResource"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsProcessResource}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSVG48x48"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSVG48x48}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Resources"}
			var names []string
			for _, elem := range structInstance.Resources {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsResourcesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsResourcesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTasksNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTasksNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Tasks"}
			var names []string
			for _, elem := range structInstance.Tasks {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsControlFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsControlFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ControlFlows"}
			var names []string
			for _, elem := range structInstance.ControlFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TaskWhoseOutControlFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.TaskWhoseOutControlFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TaskWhoseInControlFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.TaskWhoseInControlFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TaskWhoseOutDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.TaskWhoseOutDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TaskWhoseInDataFlowsNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.TaskWhoseInDataFlowsNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IF_to_allocations"}
			var names []string
			for _, rawElem := range structInstance.IF_to_allocations {
				if inst, ok := process.GongUnwrapInterface(rawElem); ok {
					names = append(names, inst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ProcessParticipantShape) -> Participant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessParticipantShapes {
				if src.Participant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ResourceAllocation) -> ProcessParticipants"}
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.ProcessParticipants {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.AllocatedResourceShape) -> Participant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedResourceShapes {
				if src.Participant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ParticipantWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ParticipantWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> ParticipantsWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ParticipantsWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ParticipantShape) -> Participant"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ParticipantShapes {
				if src.Participant == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> Participants"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.Participants {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> ParticipantWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.ParticipantWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ParticipantShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.ParticipantShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Participant"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "WidthWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> Participant_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ParticipantShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ParticipantShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Participant"}
			val := ""
			if structInstance.Participant != nil {
				val = structInstance.Participant.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "WidthWeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.WidthWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> Participant_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Participant_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Process_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Process"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSVG48x48"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DiagramProcesss"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DiagramProcessWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubProcessNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubProcesses"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Participants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DataFlows"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDataFlowsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExternalParticipantWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.AllocatedProcessShape) -> Process"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> ProcesssWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> AllocatedProcessesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ExternalParticipant) -> Processes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> RootProcesses"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> ProcesssWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Process) -> SubProcesses"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ProcessShape) -> Process"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Task) -> Type"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Process_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSVG48x48"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSVG48x48}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DiagramProcesss"}
			var names []string
			for _, elem := range structInstance.DiagramProcesss {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DiagramProcessWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.DiagramProcessWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubProcessNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubProcessNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubProcesses"}
			var names []string
			for _, elem := range structInstance.SubProcesses {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Participants"}
			var names []string
			for _, elem := range structInstance.Participants {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParticipantWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ParticipantWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DataFlows"}
			var names []string
			for _, elem := range structInstance.DataFlows {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDataFlowsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDataFlowsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipants"}
			var names []string
			for _, elem := range structInstance.ExternalParticipants {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExternalParticipantWhoseNodeIsExpanded"}
			var names []string
			for _, elem := range structInstance.ExternalParticipantWhoseNodeIsExpanded {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.AllocatedProcessShape) -> Process"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedProcessShapes {
				if src.Process == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> ProcesssWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ProcesssWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> AllocatedProcessesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedProcessesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ExternalParticipant) -> Processes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ExternalParticipants {
				for _, target := range src.Processes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> RootProcesses"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootProcesses {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> ProcesssWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ProcesssWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Process) -> SubProcesses"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.SubProcesses {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ProcessShape) -> Process"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ProcessShapes {
				if src.Process == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Task) -> Type"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Tasks {
				if src.Type == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_ProcessShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.ProcessShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Process"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> Process_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ProcessShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ProcessShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Process"}
			val := ""
			if structInstance.Process != nil {
				val = structInstance.Process.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> Process_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Process_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Resource_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Resource"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Acronym"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSubResourcesNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SVG"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSVG48x48"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IF_to_allocations"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ProcessResourceShape) -> Resource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ResourceAllocation) -> ProcessResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.AllocatedResourceShape) -> Resource"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> AllocatedResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ExternalParticipant) -> Resources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> RootResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Library) -> ResourcesWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> Resources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Resource) -> SubResources"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Resource_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Acronym"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Acronym)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SubResources"}
			var names []string
			for _, elem := range structInstance.SubResources {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSubResourcesNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSubResourcesNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SVG"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.SVG)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSVG48x48"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSVG48x48}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IF_to_allocations"}
			var names []string
			for _, rawElem := range structInstance.IF_to_allocations {
				if inst, ok := process.GongUnwrapInterface(rawElem); ok {
					names = append(names, inst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ProcessResourceShape) -> Resource"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessResourceShapes {
				if src.Resource == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ResourceAllocation) -> ProcessResources"}
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.ProcessResources {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.AllocatedResourceShape) -> Resource"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedResourceShapes {
				if src.Resource == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> AllocatedResourcesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedResourcesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ExternalParticipant) -> Resources"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ExternalParticipants {
				for _, target := range src.Resources {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> RootResources"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootResources {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Library) -> ResourcesWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ResourcesWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> Resources"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.Resources {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Resource) -> SubResources"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Resources {
				for _, target := range src.SubResources {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Task_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.Task"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Description"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ComputedPrefix"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStartTask"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsEndTask"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsForkJoin"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDecisionNode"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Type"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTaskNameNotProcessName"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ControlFlow) -> Start"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.ControlFlow) -> End"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> StartTask"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DataFlow) -> EndTask"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> TasksWhoseNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Note) -> Tasks"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.NoteTaskShape) -> Task"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> Tasks"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> TaskWhoseOutControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> TaskWhoseInControlFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> TaskWhoseOutDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.Participant) -> TaskWhoseInDataFlowsNodeIsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.TaskShape) -> Task"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_Task_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Description"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Description)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ComputedPrefix"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.ComputedPrefix)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStartTask"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStartTask}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsEndTask"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsEndTask}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsForkJoin"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsForkJoin}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDecisionNode"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDecisionNode}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Type"}
			val := ""
			if structInstance.Type != nil {
				val = structInstance.Type.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTaskNameNotProcessName"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTaskNameNotProcessName}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ControlFlow) -> Start"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlows {
				if src.Start == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.ControlFlow) -> End"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlows {
				if src.End == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> StartTask"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.StartTask == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DataFlow) -> EndTask"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.EndTask == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> TasksWhoseNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.TasksWhoseNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Note) -> Tasks"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Notes {
				for _, target := range src.Tasks {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.NoteTaskShape) -> Task"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteTaskShapes {
				if src.Task == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> Tasks"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.Tasks {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> TaskWhoseOutControlFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseOutControlFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> TaskWhoseInControlFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseInControlFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> TaskWhoseOutDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseOutDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.Participant) -> TaskWhoseInDataFlowsNodeIsExpanded"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseInDataFlowsNodeIsExpanded {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.TaskShape) -> Task"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.TaskShapes {
				if src.Task == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_TaskShape_ProcessStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "process.TaskShape"
	tbl.HasColumnSorting = true
	tbl.HasFiltering = true
	tbl.HasPaginator = true

	colID := new(table_models.DisplayedColumn)
	colID.Name = "ID"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colID)

	colDel := new(table_models.DisplayedColumn)
	colDel.Name = "Delete"
	tbl.DisplayedColumns = append(tbl.DisplayedColumns, colDel)

	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Name"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Task"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsVertical"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsNameDisplayed"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "X"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Y"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Height"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHidden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPresentationOverridden"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Color"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FillOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stroke"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeOpacity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrokeDashArray"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontSize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontWeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FontColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(process.DiagramProcess) -> Task_Shapes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.TaskShape]()

	for _, structInstance := range instances {
		row := new(table_models.Row)
		row.Name = structInstance.GetName()

		_captured := structInstance
		row.Impl = &tableRowUpdater{
			onClick: func() {
				FillUpFormFromGongstruct(_captured, probe)
			},
		}

		cellID := &table_models.Cell{Name: "ID"}
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ProcessStage.GetOrder(structInstance))}
		row.Cells = append(row.Cells, cellID)

		cellDel := &table_models.Cell{Name: "Delete Icon"}
		cellIcon := &table_models.CellIcon{
			Name:                fmt.Sprintf("Delete %s", structInstance.GetName()),
			Icon:                string(maticons.BUTTON_delete),
			NeedsConfirmation:   true,
			ConfirmationMessage: "Do you confirm you want to delete this instance?",
		}
		cellIcon.Impl = &table_models.FunctionalCellIconProxy{
			OnUpdated: func(stage *table_models.Stage, ci, uci *table_models.CellIcon) {
				_captured.UnstageVoid(probe.stageOfInterest.ProcessStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_TaskShape_ProcessStage(probe)
				probe.ux_tree()
				if probe.docStager != nil {
					probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
					probe.docStager.Svg()
					probe.docStager.Tree()
				}
			},
		}
		cellDel.CellIcon = cellIcon
		row.Cells = append(row.Cells, cellDel)


		{
			cell := &table_models.Cell{Name: "Name"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Name)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Task"}
			val := ""
			if structInstance.Task != nil {
				val = structInstance.Task.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsVertical"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsVertical}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsNameDisplayed"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsNameDisplayed}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "X"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.X)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Y"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Y)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Height"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Height)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHidden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHidden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPresentationOverridden"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPresentationOverridden}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Color"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Color)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FillOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FillOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stroke"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.Stroke)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeOpacity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrokeOpacity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrokeDashArray"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.StrokeDashArray)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontSize"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontSize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontWeight"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontWeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FontColor"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.FontColor)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(process.DiagramProcess) -> Task_Shapes"}
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Task_Shapes {
					if target == structInstance {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}


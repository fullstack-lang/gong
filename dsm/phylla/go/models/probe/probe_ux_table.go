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

	"github.com/fullstack-lang/gong/dsm/phylla/go/models"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/stool"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/sofa"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/music"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/mirror"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/lowtable"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clocklegacy"
	"github.com/fullstack-lang/gong/dsm/phylla/go/models/abstract/clock"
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
	case "models.Angle0Shape", "Angle0Shape":
		updateStageSetTable_Angle0Shape_Stage(probe)
	case "models.BottomCurvePlane1Shape", "BottomCurvePlane1Shape":
		updateStageSetTable_BottomCurvePlane1Shape_Stage(probe)
	case "models.BottomCurvePlane2Shape", "BottomCurvePlane2Shape":
		updateStageSetTable_BottomCurvePlane2Shape_Stage(probe)
	case "models.CarvedOutBottomCurvePlane1Shape", "CarvedOutBottomCurvePlane1Shape":
		updateStageSetTable_CarvedOutBottomCurvePlane1Shape_Stage(probe)
	case "models.CarvedOutTopCurvePlane1Shape", "CarvedOutTopCurvePlane1Shape":
		updateStageSetTable_CarvedOutTopCurvePlane1Shape_Stage(probe)
	case "models.CarvedOutVaseTrapezeRingShape", "CarvedOutVaseTrapezeRingShape":
		updateStageSetTable_CarvedOutVaseTrapezeRingShape_Stage(probe)
	case "models.Circumference3DShape", "Circumference3DShape":
		updateStageSetTable_Circumference3DShape_Stage(probe)
	case "models.Clock2DDiagram", "Clock2DDiagram":
		updateStageSetTable_Clock2DDiagram_Stage(probe)
	case "models.Clock3DDiagram", "Clock3DDiagram":
		updateStageSetTable_Clock3DDiagram_Stage(probe)
	case "models.ClockLegacy3DDiagram", "ClockLegacy3DDiagram":
		updateStageSetTable_ClockLegacy3DDiagram_Stage(probe)
	case "models.CutLine3DShape", "CutLine3DShape":
		updateStageSetTable_CutLine3DShape_Stage(probe)
	case "models.Leaves3DShape", "Leaves3DShape":
		updateStageSetTable_Leaves3DShape_Stage(probe)
	case "models.Library", "Library":
		updateStageSetTable_Library_Stage(probe)
	case "models.Mirror3DDiagram", "Mirror3DDiagram":
		updateStageSetTable_Mirror3DDiagram_Stage(probe)
	case "models.OriginalPoints3DShape", "OriginalPoints3DShape":
		updateStageSetTable_OriginalPoints3DShape_Stage(probe)
	case "models.ParastichyMCurves3DShape", "ParastichyMCurves3DShape":
		updateStageSetTable_ParastichyMCurves3DShape_Stage(probe)
	case "models.ParastichyNCurves3DShape", "ParastichyNCurves3DShape":
		updateStageSetTable_ParastichyNCurves3DShape_Stage(probe)
	case "models.Plant2DDiagram", "Plant2DDiagram":
		updateStageSetTable_Plant2DDiagram_Stage(probe)
	case "models.Plant3DDiagram", "Plant3DDiagram":
		updateStageSetTable_Plant3DDiagram_Stage(probe)
	case "models.PlantAbstract", "PlantAbstract":
		updateStageSetTable_PlantAbstract_Stage(probe)
	case "models.Rendered3DShape", "Rendered3DShape":
		updateStageSetTable_Rendered3DShape_Stage(probe)
	case "models.SampledPoints3DShape", "SampledPoints3DShape":
		updateStageSetTable_SampledPoints3DShape_Stage(probe)
	case "models.Sofa3DDiagram", "Sofa3DDiagram":
		updateStageSetTable_Sofa3DDiagram_Stage(probe)
	case "models.StackOfRotatedCarvedOutVaseTrapezeRingsShape", "StackOfRotatedCarvedOutVaseTrapezeRingsShape":
		updateStageSetTable_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(probe)
	case "models.StemCylinder3DShape", "StemCylinder3DShape":
		updateStageSetTable_StemCylinder3DShape_Stage(probe)
	case "models.Stool2DDiagram", "Stool2DDiagram":
		updateStageSetTable_Stool2DDiagram_Stage(probe)
	case "models.Stool3DDiagram", "Stool3DDiagram":
		updateStageSetTable_Stool3DDiagram_Stage(probe)
	case "models.Table3DDiagram", "Table3DDiagram":
		updateStageSetTable_Table3DDiagram_Stage(probe)
	case "models.TopCurvePlane1Shape", "TopCurvePlane1Shape":
		updateStageSetTable_TopCurvePlane1Shape_Stage(probe)
	case "models.TopCurvePlane2Shape", "TopCurvePlane2Shape":
		updateStageSetTable_TopCurvePlane2Shape_Stage(probe)
	case "models.TubeVase3DDiagram", "TubeVase3DDiagram":
		updateStageSetTable_TubeVase3DDiagram_Stage(probe)
	case "models.TubeVaseAbstract", "TubeVaseAbstract":
		updateStageSetTable_TubeVaseAbstract_Stage(probe)
	case "models.Vase2DDiagram", "Vase2DDiagram":
		updateStageSetTable_Vase2DDiagram_Stage(probe)
	case "models.VaseTrapezeBasePlateShape", "VaseTrapezeBasePlateShape":
		updateStageSetTable_VaseTrapezeBasePlateShape_Stage(probe)
	case "models.VaseTrapezeRingShape", "VaseTrapezeRingShape":
		updateStageSetTable_VaseTrapezeRingShape_Stage(probe)
	case "stool.StoolAbstract":
		updateStageSetTable_StoolAbstract_StoolStage(probe)
	case "sofa.SofaAbstract":
		updateStageSetTable_SofaAbstract_SofaStage(probe)
	case "music.MusicAbstract":
		updateStageSetTable_MusicAbstract_MusicStage(probe)
	case "mirror.MirrorAbstract":
		updateStageSetTable_MirrorAbstract_MirrorStage(probe)
	case "lowtable.TableAbstract":
		updateStageSetTable_TableAbstract_LowtableStage(probe)
	case "clocklegacy.ClockLegacyAbstract":
		updateStageSetTable_ClockLegacyAbstract_ClocklegacyStage(probe)
	case "clock.ClockAbstract":
		updateStageSetTable_ClockAbstract_ClockStage(probe)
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

func updateStageSetTable_Angle0Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Angle0Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> Angle0Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Angle0Shape]()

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
				updateStageSetTable_Angle0Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> Angle0Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.Angle0Shape == structInstance {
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

func updateStageSetTable_BottomCurvePlane1Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.BottomCurvePlane1Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> BottomCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.BottomCurvePlane1Shape]()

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
				updateStageSetTable_BottomCurvePlane1Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> BottomCurvePlane1Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.BottomCurvePlane1Shape == structInstance {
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

func updateStageSetTable_BottomCurvePlane2Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.BottomCurvePlane2Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> BottomCurvePlane2Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.BottomCurvePlane2Shape]()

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
				updateStageSetTable_BottomCurvePlane2Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> BottomCurvePlane2Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.BottomCurvePlane2Shape == structInstance {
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

func updateStageSetTable_CarvedOutBottomCurvePlane1Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.CarvedOutBottomCurvePlane1Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> CarvedOutBottomCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.CarvedOutBottomCurvePlane1Shape]()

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
				updateStageSetTable_CarvedOutBottomCurvePlane1Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> CarvedOutBottomCurvePlane1Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.CarvedOutBottomCurvePlane1Shape == structInstance {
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

func updateStageSetTable_CarvedOutTopCurvePlane1Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.CarvedOutTopCurvePlane1Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> CarvedOutTopCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.CarvedOutTopCurvePlane1Shape]()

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
				updateStageSetTable_CarvedOutTopCurvePlane1Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> CarvedOutTopCurvePlane1Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.CarvedOutTopCurvePlane1Shape == structInstance {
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

func updateStageSetTable_CarvedOutVaseTrapezeRingShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.CarvedOutVaseTrapezeRingShape"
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
		col.Name = "(models.TubeVase3DDiagram) -> CarvedOutVaseTrapezeRingShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.CarvedOutVaseTrapezeRingShape]()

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
				updateStageSetTable_CarvedOutVaseTrapezeRingShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> CarvedOutVaseTrapezeRingShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.CarvedOutVaseTrapezeRingShape == structInstance {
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

func updateStageSetTable_Circumference3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Circumference3DShape"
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
		col.Name = "(models.Plant3DDiagram) -> Circumference3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Circumference3DShape]()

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
				updateStageSetTable_Circumference3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> Circumference3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.Circumference3DShape == structInstance {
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

func updateStageSetTable_Clock2DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Clock2DDiagram"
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
		col.Name = "Zoom"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenAxesShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Clock2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Clock2DDiagram]()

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
				updateStageSetTable_Clock2DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "Zoom"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Zoom)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenAxesShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenAxesShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Clock2DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Clock2DDiagrams {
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

func updateStageSetTable_Clock3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Clock3DDiagram"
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
		col.Name = "IsHiddenClockOuterDisc3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenClockHoursDisc3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenClockMinutesDisc3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Clock3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Clock3DDiagram]()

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
				updateStageSetTable_Clock3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenClockOuterDisc3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenClockOuterDisc3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenClockHoursDisc3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenClockHoursDisc3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenClockMinutesDisc3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenClockMinutesDisc3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Clock3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Clock3DDiagrams {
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

func updateStageSetTable_ClockLegacy3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ClockLegacy3DDiagram"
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
		col.Name = "IsHiddenClockTopCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTorus3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> ClockLegacy3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ClockLegacy3DDiagram]()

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
				updateStageSetTable_ClockLegacy3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenClockTopCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenClockTopCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTorus3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTorus3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSampledPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSampledPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SampledPoints3DShape"}
			val := ""
			if structInstance.SampledPoints3DShape != nil {
				val = structInstance.SampledPoints3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> ClockLegacy3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.ClockLegacy3DDiagrams {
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

func updateStageSetTable_CutLine3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.CutLine3DShape"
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
		col.Name = "(models.Plant3DDiagram) -> CutLine3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.CutLine3DShape]()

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
				updateStageSetTable_CutLine3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> CutLine3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.CutLine3DShape == structInstance {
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

func updateStageSetTable_Leaves3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Leaves3DShape"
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
		col.Name = "(models.Plant3DDiagram) -> Leaves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Leaves3DShape]()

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
				updateStageSetTable_Leaves3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> Leaves3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.Leaves3DShape == structInstance {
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
		col.Name = "Plants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SubLibraries"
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
		col.Name = "RenderingPrecision"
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
		col.Name = "(models.Library) -> SubLibraries"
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
			cell := &table_models.Cell{Name: "Plants"}
			var names []string
			for _, elem := range structInstance.Plants {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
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
			cell := &table_models.Cell{Name: "RenderingPrecision"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.RenderingPrecision)}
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

		tbl.Rows = append(tbl.Rows, row)
	}

	probe.tableStage.StageBranch(tbl)
	probe.tableStage.Commit()
}

func updateStageSetTable_Mirror3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Mirror3DDiagram"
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
		col.Name = "IsHiddenMirrorCore3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenMirrorPetals3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenMirrorSupport3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Mirror3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Mirror3DDiagram]()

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
				updateStageSetTable_Mirror3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenMirrorCore3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenMirrorCore3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenMirrorPetals3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenMirrorPetals3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenMirrorSupport3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenMirrorSupport3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Mirror3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Mirror3DDiagrams {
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

func updateStageSetTable_OriginalPoints3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.OriginalPoints3DShape"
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
		col.Name = "(models.TubeVase3DDiagram) -> OriginalPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.OriginalPoints3DShape]()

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
				updateStageSetTable_OriginalPoints3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> OriginalPoints3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.OriginalPoints3DShape == structInstance {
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

func updateStageSetTable_ParastichyMCurves3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ParastichyMCurves3DShape"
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
		col.Name = "(models.Plant3DDiagram) -> ParastichyMCurves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ParastichyMCurves3DShape]()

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
				updateStageSetTable_ParastichyMCurves3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> ParastichyMCurves3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.ParastichyMCurves3DShape == structInstance {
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

func updateStageSetTable_ParastichyNCurves3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.ParastichyNCurves3DShape"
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
		col.Name = "(models.Plant3DDiagram) -> ParastichyNCurves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.ParastichyNCurves3DShape]()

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
				updateStageSetTable_ParastichyNCurves3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> ParastichyNCurves3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.ParastichyNCurves3DShape == structInstance {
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

func updateStageSetTable_Plant2DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Plant2DDiagram"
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
		col.Name = "OriginX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "OriginY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Zoom"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsRhombusNodesExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsArcNodesExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenAxesShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenReferenceRhombus"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPlantCircumferenceShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenGridPathShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRhombusGridShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenExplanationTextShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedReferenceRhombus"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedPlantCircumferenceShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedGridPathShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedRhombusGridShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenGrowthPathRhombusGridShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenGrowthVectorShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPerpendicularVectorGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenBaseVectorShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenArcNormalVectorShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStartArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenMidArcVectorShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEndArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenGrowthCurve2D"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfGrowthCurve2DByGrowthVector"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Plant2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Plant2DDiagram]()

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
				updateStageSetTable_Plant2DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "OriginX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.OriginX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "OriginY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.OriginY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Zoom"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Zoom)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsRhombusNodesExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsRhombusNodesExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsArcNodesExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsArcNodesExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenAxesShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenAxesShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenReferenceRhombus"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenReferenceRhombus}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPlantCircumferenceShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPlantCircumferenceShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenGridPathShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenGridPathShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRhombusGridShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRhombusGridShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenExplanationTextShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenExplanationTextShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedReferenceRhombus"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedReferenceRhombus}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedPlantCircumferenceShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedPlantCircumferenceShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedGridPathShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedGridPathShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedRhombusGridShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedRhombusGridShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenGrowthPathRhombusGridShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenGrowthPathRhombusGridShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenGrowthVectorShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenGrowthVectorShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPerpendicularVectorGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPerpendicularVectorGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenBaseVectorShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenBaseVectorShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenArcNormalVectorShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenArcNormalVectorShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStartArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStartArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenMidArcVectorShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenMidArcVectorShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEndArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEndArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenGrowthCurve2D"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenGrowthCurve2D}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfGrowthCurve2DByGrowthVector"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfGrowthCurve2DByGrowthVector}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Plant2DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Plant2DDiagrams {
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

func updateStageSetTable_Plant3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Plant3DDiagram"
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
		col.Name = "IsHiddenStemCylinder3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StemCylinder3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenParastichyNCurves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParastichyNCurves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenParastichyMCurves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ParastichyMCurves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCutLine3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CutLine3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCircumference3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Circumference3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenLeaves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Leaves3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Plant3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Plant3DDiagram]()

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
				updateStageSetTable_Plant3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenStemCylinder3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStemCylinder3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StemCylinder3DShape"}
			val := ""
			if structInstance.StemCylinder3DShape != nil {
				val = structInstance.StemCylinder3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenParastichyNCurves3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenParastichyNCurves3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParastichyNCurves3DShape"}
			val := ""
			if structInstance.ParastichyNCurves3DShape != nil {
				val = structInstance.ParastichyNCurves3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenParastichyMCurves3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenParastichyMCurves3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ParastichyMCurves3DShape"}
			val := ""
			if structInstance.ParastichyMCurves3DShape != nil {
				val = structInstance.ParastichyMCurves3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCutLine3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCutLine3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CutLine3DShape"}
			val := ""
			if structInstance.CutLine3DShape != nil {
				val = structInstance.CutLine3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCircumference3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCircumference3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Circumference3DShape"}
			val := ""
			if structInstance.Circumference3DShape != nil {
				val = structInstance.Circumference3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenLeaves3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenLeaves3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Leaves3DShape"}
			val := ""
			if structInstance.Leaves3DShape != nil {
				val = structInstance.Leaves3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Plant3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Plant3DDiagrams {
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

func updateStageSetTable_PlantAbstract_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.PlantAbstract"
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
		col.Name = "N"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "M"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StackHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RhombusInsideAngle"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RhombusSideLength"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PlantType"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TubeVaseAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StoolAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ClockLegacyAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ClockAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MirrorAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TableAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SofaAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MusicAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CurrentView"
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
		col.Name = "IsSelected"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPlant2DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Plant2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsPlant3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Plant3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsVase2DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Vase2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTubeVase3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TubeVase3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStool2DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stool2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStool3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Stool3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsClockLegacy3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ClockLegacy3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsClock2DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Clock2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsClock3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Clock3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsMirror3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Mirror3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTable3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Table3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSofa3DDiagramsNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Sofa3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Library) -> Plants"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.PlantAbstract]()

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
				updateStageSetTable_PlantAbstract_Stage(probe)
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
			cell := &table_models.Cell{Name: "N"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.N)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "M"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.M)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StackHeight"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.StackHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RhombusInsideAngle"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RhombusInsideAngle)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RhombusSideLength"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RhombusSideLength)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PlantType"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.PlantType)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TubeVaseAbstract"}
			val := ""
			if structInstance.TubeVaseAbstract != nil {
				val = structInstance.TubeVaseAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StoolAbstract"}
			val := ""
			if structInstance.StoolAbstract != nil {
				val = structInstance.StoolAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ClockLegacyAbstract"}
			val := ""
			if structInstance.ClockLegacyAbstract != nil {
				val = structInstance.ClockLegacyAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ClockAbstract"}
			val := ""
			if structInstance.ClockAbstract != nil {
				val = structInstance.ClockAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MirrorAbstract"}
			val := ""
			if structInstance.MirrorAbstract != nil {
				val = structInstance.MirrorAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TableAbstract"}
			val := ""
			if structInstance.TableAbstract != nil {
				val = structInstance.TableAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SofaAbstract"}
			val := ""
			if structInstance.SofaAbstract != nil {
				val = structInstance.SofaAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MusicAbstract"}
			val := ""
			if structInstance.MusicAbstract != nil {
				val = structInstance.MusicAbstract.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CurrentView"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.CurrentView)}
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
			cell := &table_models.Cell{Name: "IsSelected"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSelected}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPlant2DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPlant2DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Plant2DDiagrams"}
			var names []string
			for _, elem := range structInstance.Plant2DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsPlant3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsPlant3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Plant3DDiagrams"}
			var names []string
			for _, elem := range structInstance.Plant3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsVase2DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsVase2DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Vase2DDiagrams"}
			var names []string
			for _, elem := range structInstance.Vase2DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTubeVase3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTubeVase3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TubeVase3DDiagrams"}
			var names []string
			for _, elem := range structInstance.TubeVase3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStool2DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStool2DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stool2DDiagrams"}
			var names []string
			for _, elem := range structInstance.Stool2DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStool3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStool3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Stool3DDiagrams"}
			var names []string
			for _, elem := range structInstance.Stool3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsClockLegacy3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsClockLegacy3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ClockLegacy3DDiagrams"}
			var names []string
			for _, elem := range structInstance.ClockLegacy3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsClock2DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsClock2DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Clock2DDiagrams"}
			var names []string
			for _, elem := range structInstance.Clock2DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsClock3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsClock3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Clock3DDiagrams"}
			var names []string
			for _, elem := range structInstance.Clock3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsMirror3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsMirror3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Mirror3DDiagrams"}
			var names []string
			for _, elem := range structInstance.Mirror3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTable3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTable3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Table3DDiagrams"}
			var names []string
			for _, elem := range structInstance.Table3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSofa3DDiagramsNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSofa3DDiagramsNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Sofa3DDiagrams"}
			var names []string
			for _, elem := range structInstance.Sofa3DDiagrams {
				if elem != nil {
					names = append(names, elem.GetName())
				}
			}
			cell.CellString = &table_models.CellString{Value: strings.Join(names, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Library) -> Plants"}
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.Plants {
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

func updateStageSetTable_Rendered3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Rendered3DShape"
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
		col.Name = "ViewX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ViewY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ViewZ"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TargetX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TargetY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TargetZ"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Fov"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Clock3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.ClockLegacy3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Mirror3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Plant3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Sofa3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Stool3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Table3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.TubeVase3DDiagram) -> Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Rendered3DShape]()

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
				updateStageSetTable_Rendered3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "ViewX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ViewX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ViewY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ViewY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ViewZ"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ViewZ)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TargetX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TargetX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TargetY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TargetY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TargetZ"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TargetZ)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Fov"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Fov)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Clock3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Clock3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.ClockLegacy3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.ClockLegacy3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Mirror3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Mirror3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Sofa3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Sofa3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Stool3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Stool3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Table3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Table3DDiagrams {
				if src.Rendered3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> Rendered3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.Rendered3DShape == structInstance {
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

func updateStageSetTable_SampledPoints3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.SampledPoints3DShape"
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
		col.Name = "(models.ClockLegacy3DDiagram) -> SampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Stool3DDiagram) -> SampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.TubeVase3DDiagram) -> SampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.SampledPoints3DShape]()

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
				updateStageSetTable_SampledPoints3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.ClockLegacy3DDiagram) -> SampledPoints3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.ClockLegacy3DDiagrams {
				if src.SampledPoints3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Stool3DDiagram) -> SampledPoints3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Stool3DDiagrams {
				if src.SampledPoints3DShape == structInstance {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			cell.CellString = &table_models.CellString{Value: strings.Join(refNames, ", ")}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> SampledPoints3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.SampledPoints3DShape == structInstance {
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

func updateStageSetTable_Sofa3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Sofa3DDiagram"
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
		col.Name = "IsHiddenSofaBody3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSofaSpectatorRays3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSofaClassicalWireframe3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Sofa3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Sofa3DDiagram]()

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
				updateStageSetTable_Sofa3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenSofaBody3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSofaBody3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSofaSpectatorRays3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSofaSpectatorRays3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSofaClassicalWireframe3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSofaClassicalWireframe3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Sofa3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Sofa3DDiagrams {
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

func updateStageSetTable_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.StackOfRotatedCarvedOutVaseTrapezeRingsShape"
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
		col.Name = "(models.TubeVase3DDiagram) -> StackOfRotatedCarvedOutVaseTrapezeRingsShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.StackOfRotatedCarvedOutVaseTrapezeRingsShape]()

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
				updateStageSetTable_StackOfRotatedCarvedOutVaseTrapezeRingsShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> StackOfRotatedCarvedOutVaseTrapezeRingsShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.StackOfRotatedCarvedOutVaseTrapezeRingsShape == structInstance {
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

func updateStageSetTable_StemCylinder3DShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.StemCylinder3DShape"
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
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.Plant3DDiagram) -> StemCylinder3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.StemCylinder3DShape]()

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
				updateStageSetTable_StemCylinder3DShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.Plant3DDiagram) -> StemCylinder3DShape"}
			var refNames []string
			for src := range probe.stageOfInterest.Plant3DDiagrams {
				if src.StemCylinder3DShape == structInstance {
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

func updateStageSetTable_Stool2DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Stool2DDiagram"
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
		col.Name = "Zoom"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenAxesShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Stool2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Stool2DDiagram]()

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
				updateStageSetTable_Stool2DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "Zoom"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Zoom)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenAxesShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenAxesShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Stool2DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Stool2DDiagrams {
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

func updateStageSetTable_Stool3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Stool3DDiagram"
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
		col.Name = "IsHiddenSeatTopCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedSeatTopCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSeatBottomCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedSeatBottomCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTorus3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedTorusShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedSampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEyeSampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEyeCornersSampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEye3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEyeSeatBottomCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEyeStoolBottomCurveShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSeat3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEyeVolume3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSeatAndLegs3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenRotatedSeatAndLegs3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCarvingTetons3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCarvingTrunk3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Stool3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Stool3DDiagram]()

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
				updateStageSetTable_Stool3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenSeatTopCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSeatTopCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedSeatTopCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedSeatTopCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSeatBottomCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSeatBottomCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedSeatBottomCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedSeatBottomCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTorus3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTorus3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedTorusShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedTorusShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSampledPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSampledPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SampledPoints3DShape"}
			val := ""
			if structInstance.SampledPoints3DShape != nil {
				val = structInstance.SampledPoints3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedSampledPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedSampledPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEyeSampledPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEyeSampledPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEyeCornersSampledPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEyeCornersSampledPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEye3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEye3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEyeSeatBottomCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEyeSeatBottomCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEyeStoolBottomCurveShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEyeStoolBottomCurveShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSeat3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSeat3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEyeVolume3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEyeVolume3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSeatAndLegs3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSeatAndLegs3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenRotatedSeatAndLegs3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenRotatedSeatAndLegs3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCarvingTetons3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCarvingTetons3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCarvingTrunk3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCarvingTrunk3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Stool3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Stool3DDiagrams {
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

func updateStageSetTable_Table3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Table3DDiagram"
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
		col.Name = "IsHiddenTableInner3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTableExtensions3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTableLegs3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Table3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Table3DDiagram]()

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
				updateStageSetTable_Table3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenTableInner3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTableInner3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTableExtensions3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTableExtensions3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTableLegs3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTableLegs3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Table3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Table3DDiagrams {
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

func updateStageSetTable_TopCurvePlane1Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.TopCurvePlane1Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> TopCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.TopCurvePlane1Shape]()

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
				updateStageSetTable_TopCurvePlane1Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> TopCurvePlane1Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.TopCurvePlane1Shape == structInstance {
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

func updateStageSetTable_TopCurvePlane2Shape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.TopCurvePlane2Shape"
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
		col.Name = "(models.TubeVase3DDiagram) -> TopCurvePlane2Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.TopCurvePlane2Shape]()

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
				updateStageSetTable_TopCurvePlane2Shape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> TopCurvePlane2Shape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.TopCurvePlane2Shape == structInstance {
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

func updateStageSetTable_TubeVase3DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.TubeVase3DDiagram"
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
		col.Name = "IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTorusStackShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenVerticalTorusStackShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPartiallyRotatedTorusShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfPartiallyRotatedTorusShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPointsAndLines3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenKeyHole3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenKey3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenVolumeKey3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTorusEdge3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenSampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenOriginalPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenAngle0Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTiledFloor3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenBottomCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopCurvePlane2Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenBottomCurvePlane2Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCarvedOutTopCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCarvedOutBottomCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenVaseTrapezeRingShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenCarvedOutVaseTrapezeRingShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenVaseTrapezeBasePlateShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenVoidLamps3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStruts3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "AmbientLightLevel"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsCutoffEnabled"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsCutoffHelperVisible"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsCutoffFlipped"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CutoffAxis"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CutoffOffset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Rendered3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SampledPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "OriginalPoints3DShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Angle0Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TopCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BottomCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TopCurvePlane2Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BottomCurvePlane2Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CarvedOutTopCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CarvedOutBottomCurvePlane1Shape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VaseTrapezeRingShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CarvedOutVaseTrapezeRingShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StackOfRotatedCarvedOutVaseTrapezeRingsShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VaseTrapezeBasePlateShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> TubeVase3DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.TubeVase3DDiagram]()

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
				updateStageSetTable_TubeVase3DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfPartiallyRotatedGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTorusStackShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTorusStackShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenVerticalTorusStackShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenVerticalTorusStackShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPartiallyRotatedTorusShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPartiallyRotatedTorusShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfPartiallyRotatedTorusShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfPartiallyRotatedTorusShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPointsAndLines3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPointsAndLines3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenKeyHole3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenKeyHole3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenKey3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenKey3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenVolumeKey3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenVolumeKey3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTorusEdge3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTorusEdge3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenSampledPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenSampledPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenOriginalPoints3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenOriginalPoints3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenAngle0Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenAngle0Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTiledFloor3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTiledFloor3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopCurvePlane1Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopCurvePlane1Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenBottomCurvePlane1Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenBottomCurvePlane1Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopCurvePlane2Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopCurvePlane2Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenBottomCurvePlane2Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenBottomCurvePlane2Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCarvedOutTopCurvePlane1Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCarvedOutTopCurvePlane1Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCarvedOutBottomCurvePlane1Shape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCarvedOutBottomCurvePlane1Shape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenVaseTrapezeRingShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenVaseTrapezeRingShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenCarvedOutVaseTrapezeRingShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenCarvedOutVaseTrapezeRingShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfRotatedCarvedOutVaseTrapezeRingsShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenVaseTrapezeBasePlateShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenVaseTrapezeBasePlateShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenVoidLamps3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenVoidLamps3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStruts3DShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStruts3DShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "AmbientLightLevel"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.AmbientLightLevel)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsCutoffEnabled"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsCutoffEnabled}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsCutoffHelperVisible"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsCutoffHelperVisible}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsCutoffFlipped"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsCutoffFlipped}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CutoffAxis"}
			cell.CellString = &table_models.CellString{Value: fmt.Sprintf("%v", structInstance.CutoffAxis)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CutoffOffset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CutoffOffset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Rendered3DShape"}
			val := ""
			if structInstance.Rendered3DShape != nil {
				val = structInstance.Rendered3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SampledPoints3DShape"}
			val := ""
			if structInstance.SampledPoints3DShape != nil {
				val = structInstance.SampledPoints3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "OriginalPoints3DShape"}
			val := ""
			if structInstance.OriginalPoints3DShape != nil {
				val = structInstance.OriginalPoints3DShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Angle0Shape"}
			val := ""
			if structInstance.Angle0Shape != nil {
				val = structInstance.Angle0Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TopCurvePlane1Shape"}
			val := ""
			if structInstance.TopCurvePlane1Shape != nil {
				val = structInstance.TopCurvePlane1Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BottomCurvePlane1Shape"}
			val := ""
			if structInstance.BottomCurvePlane1Shape != nil {
				val = structInstance.BottomCurvePlane1Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TopCurvePlane2Shape"}
			val := ""
			if structInstance.TopCurvePlane2Shape != nil {
				val = structInstance.TopCurvePlane2Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BottomCurvePlane2Shape"}
			val := ""
			if structInstance.BottomCurvePlane2Shape != nil {
				val = structInstance.BottomCurvePlane2Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CarvedOutTopCurvePlane1Shape"}
			val := ""
			if structInstance.CarvedOutTopCurvePlane1Shape != nil {
				val = structInstance.CarvedOutTopCurvePlane1Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CarvedOutBottomCurvePlane1Shape"}
			val := ""
			if structInstance.CarvedOutBottomCurvePlane1Shape != nil {
				val = structInstance.CarvedOutBottomCurvePlane1Shape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VaseTrapezeRingShape"}
			val := ""
			if structInstance.VaseTrapezeRingShape != nil {
				val = structInstance.VaseTrapezeRingShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CarvedOutVaseTrapezeRingShape"}
			val := ""
			if structInstance.CarvedOutVaseTrapezeRingShape != nil {
				val = structInstance.CarvedOutVaseTrapezeRingShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StackOfRotatedCarvedOutVaseTrapezeRingsShape"}
			val := ""
			if structInstance.StackOfRotatedCarvedOutVaseTrapezeRingsShape != nil {
				val = structInstance.StackOfRotatedCarvedOutVaseTrapezeRingsShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VaseTrapezeBasePlateShape"}
			val := ""
			if structInstance.VaseTrapezeBasePlateShape != nil {
				val = structInstance.VaseTrapezeBasePlateShape.GetName()
			}
			cell.CellString = &table_models.CellString{Value: val}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> TubeVase3DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.TubeVase3DDiagrams {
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

func updateStageSetTable_TubeVaseAbstract_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.TubeVaseAbstract"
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
		col.Name = "Z_Ribbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RibbonVerticalScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TopPlaneHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BottomPlaneHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BaseRingBottomPlaneHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProjectionAngle"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BasePlateHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CarvedOutTopRingsParameter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BulbousStartTangentMagnitude"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BulbousEndAngle"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BulbousEndTangentMagnitude"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasConstantThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasRingBottom"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasCurvedWall"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "WallCurvature"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasLip"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsSteppedLip"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LipHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LipWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasFillLevelLine"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasDrainageHole"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "DrainageHoleRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasFootRim"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FootRimHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FootRimWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeVerticalThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasVariableVerticalThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VerticalThicknessVariation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VerticalThicknessRandomSeed"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeRadialThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeCuttedStackFloorHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeRotatedTorusSeparation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RotationRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RadialRepetitions"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ColorCombination"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VoidLampIntensity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VoidLampDiameter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeTrajectoryOffsetX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeTrajectoryOffsetY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbStepP1P2"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ChosenStep"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeHorizontalRingsHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsTopBottomRingsVoidFilled"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "OffsetKeyX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "OffsetKeyY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HeightKey"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "WidthKey"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeKeySize"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MovieNbFrames"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsAutomaticStruts"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrutBottomJointPos"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StrutTopJointPos"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LinkCrossSectionDiameter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LinkHoleClearance"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LinkSnapTolerance"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LinkHoleChamfer"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLinkExportLaidFlat"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsDyneemaCord"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CordDiameter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CordHoleClearance"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CordHoleChamfer"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CordPeakDimpleDepth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> TubeVaseAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.TubeVaseAbstract]()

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
				updateStageSetTable_TubeVaseAbstract_Stage(probe)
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
			cell := &table_models.Cell{Name: "Z_Ribbon"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Z_Ribbon)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RibbonVerticalScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RibbonVerticalScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TopPlaneHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TopPlaneHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BottomPlaneHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BottomPlaneHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BaseRingBottomPlaneHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BaseRingBottomPlaneHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProjectionAngle"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ProjectionAngle)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BasePlateHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BasePlateHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CarvedOutTopRingsParameter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CarvedOutTopRingsParameter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BulbousStartTangentMagnitude"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BulbousStartTangentMagnitude)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BulbousEndAngle"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BulbousEndAngle)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BulbousEndTangentMagnitude"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BulbousEndTangentMagnitude)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasConstantThickness"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasConstantThickness}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasRingBottom"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasRingBottom}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasCurvedWall"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasCurvedWall}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "WallCurvature"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.WallCurvature)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasLip"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasLip}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsSteppedLip"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsSteppedLip}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LipHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LipHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LipWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LipWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasFillLevelLine"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasFillLevelLine}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasDrainageHole"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasDrainageHole}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "DrainageHoleRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.DrainageHoleRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasFootRim"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasFootRim}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FootRimHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FootRimHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FootRimWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FootRimWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeVerticalThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeVerticalThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasVariableVerticalThickness"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasVariableVerticalThickness}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VerticalThicknessVariation"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.VerticalThicknessVariation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VerticalThicknessRandomSeed"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.VerticalThicknessRandomSeed)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeRadialThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeRadialThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeCuttedStackFloorHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeCuttedStackFloorHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeRotatedTorusSeparation"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeRotatedTorusSeparation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RotationRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RotationRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RadialRepetitions"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RadialRepetitions)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ColorCombination"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.ColorCombination)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VoidLampIntensity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.VoidLampIntensity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VoidLampDiameter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.VoidLampDiameter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeTrajectoryOffsetX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeTrajectoryOffsetX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeTrajectoryOffsetY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeTrajectoryOffsetY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbStepP1P2"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.NbStepP1P2)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ChosenStep"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.ChosenStep)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeHorizontalRingsHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeHorizontalRingsHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsTopBottomRingsVoidFilled"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsTopBottomRingsVoidFilled}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "OffsetKeyX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.OffsetKeyX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "OffsetKeyY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.OffsetKeyY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HeightKey"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.HeightKey)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "WidthKey"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.WidthKey)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeKeySize"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeKeySize)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MovieNbFrames"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.MovieNbFrames)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsAutomaticStruts"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsAutomaticStruts}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrutBottomJointPos"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrutBottomJointPos)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StrutTopJointPos"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StrutTopJointPos)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LinkCrossSectionDiameter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LinkCrossSectionDiameter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LinkHoleClearance"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LinkHoleClearance)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LinkSnapTolerance"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LinkSnapTolerance)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LinkHoleChamfer"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LinkHoleChamfer)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLinkExportLaidFlat"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLinkExportLaidFlat}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsDyneemaCord"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsDyneemaCord}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CordDiameter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CordDiameter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CordHoleClearance"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CordHoleClearance)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CordHoleChamfer"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CordHoleChamfer)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CordPeakDimpleDepth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CordPeakDimpleDepth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> TubeVaseAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.TubeVaseAbstract == structInstance {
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

func updateStageSetTable_Vase2DDiagram_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.Vase2DDiagram"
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
		col.Name = "Zoom"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsVaseArcNodesExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsVaseClampingNodesExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenAxesShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenBottomStartArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenBottomEndArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenBottomStackOfGrowthCurve"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenShiftedLeftStackOfGrowthCurve"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenShiftedLeftStackOfNormalVector"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPerpendicularVectorGridHalfway"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopStartArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenShiftedBottomTopStartArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopMidArcVectorShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStartHalfwayArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopStartHalfwayArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenEndHalfwayArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopEndHalfwayArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopEndArcShapeGrid"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfGrowthCurve"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopStackOfGrowthCurve"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopGrowthCurve2D"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfGrowthCurve2D"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenTopStackOfGrowthCurve2D"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenShiftedRightGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenShiftedLeftGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStackOfRotatedGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPartiallyGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenShiftedLeftPartiallyGrowthCurve2DRibbon"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPartiallyGrowthCurve2DTrajectory"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPartiallyGrowthCurve2DTrajectoryP1P2"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenPxShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenChosenP1P2PairShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenKeyHoleShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsHiddenStrutShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsChecked"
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
		col.Name = "(models.PlantAbstract) -> Vase2DDiagrams"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.Vase2DDiagram]()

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
				updateStageSetTable_Vase2DDiagram_Stage(probe)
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
			cell := &table_models.Cell{Name: "Zoom"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Zoom)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsVaseArcNodesExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsVaseArcNodesExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsVaseClampingNodesExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsVaseClampingNodesExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenAxesShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenAxesShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenBottomStartArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenBottomStartArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenBottomEndArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenBottomEndArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenBottomStackOfGrowthCurve"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenBottomStackOfGrowthCurve}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenShiftedLeftStackOfGrowthCurve"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenShiftedLeftStackOfGrowthCurve}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenShiftedLeftStackOfNormalVector"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenShiftedLeftStackOfNormalVector}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPerpendicularVectorGridHalfway"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPerpendicularVectorGridHalfway}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopStartArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopStartArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenShiftedBottomTopStartArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenShiftedBottomTopStartArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopMidArcVectorShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopMidArcVectorShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStartHalfwayArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStartHalfwayArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopStartHalfwayArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopStartHalfwayArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenEndHalfwayArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenEndHalfwayArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopEndHalfwayArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopEndHalfwayArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopEndArcShapeGrid"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopEndArcShapeGrid}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfGrowthCurve"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfGrowthCurve}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopStackOfGrowthCurve"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopStackOfGrowthCurve}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopGrowthCurve2D"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopGrowthCurve2D}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfGrowthCurve2D"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfGrowthCurve2D}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenTopStackOfGrowthCurve2D"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenTopStackOfGrowthCurve2D}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenShiftedRightGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenShiftedRightGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenShiftedLeftGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenShiftedLeftGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStackOfRotatedGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStackOfRotatedGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPartiallyGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPartiallyGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenShiftedLeftPartiallyGrowthCurve2DRibbon"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenShiftedLeftPartiallyGrowthCurve2DRibbon}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPartiallyGrowthCurve2DTrajectory"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPartiallyGrowthCurve2DTrajectory}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPartiallyGrowthCurve2DTrajectoryP1P2"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPartiallyGrowthCurve2DTrajectoryP1P2}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenPxShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenPxShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenChosenP1P2PairShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenChosenP1P2PairShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenKeyHoleShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenKeyHoleShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsHiddenStrutShape"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsHiddenStrutShape}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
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
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> Vase2DDiagrams"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				for _, target := range src.Vase2DDiagrams {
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

func updateStageSetTable_VaseTrapezeBasePlateShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.VaseTrapezeBasePlateShape"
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
		col.Name = "(models.TubeVase3DDiagram) -> VaseTrapezeBasePlateShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.VaseTrapezeBasePlateShape]()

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
				updateStageSetTable_VaseTrapezeBasePlateShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> VaseTrapezeBasePlateShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.VaseTrapezeBasePlateShape == structInstance {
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

func updateStageSetTable_VaseTrapezeRingShape_Stage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "models.VaseTrapezeRingShape"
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
		col.Name = "(models.TubeVase3DDiagram) -> VaseTrapezeRingShape"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.GetInstancesByOrder[*models.VaseTrapezeRingShape]()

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
				updateStageSetTable_VaseTrapezeRingShape_Stage(probe)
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
			cell := &table_models.Cell{Name: "(models.TubeVase3DDiagram) -> VaseTrapezeRingShape"}
			var refNames []string
			for src := range probe.stageOfInterest.TubeVase3DDiagrams {
				if src.VaseTrapezeRingShape == structInstance {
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

func updateStageSetTable_StoolAbstract_StoolStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "stool.StoolAbstract"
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
		col.Name = "RadialRepetitions"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeTubeDiameter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeHeight3DTorus"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "StoolTorusVerticalScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeSeatThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProjectionAngle"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeEyeSeparationCriteria"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeEyeCornerControlVectorStrength"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsGrasshopperMode"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "InnerLegOffset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LegFilletRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SeatTopFilletRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsLegsReachTop"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "CarvingSeparationRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasCarvingTetons"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TetonDiameterRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> StoolAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.StoolStage.GetInstancesByOrder[*stool.StoolAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.StoolStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.StoolStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_StoolAbstract_StoolStage(probe)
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
			cell := &table_models.Cell{Name: "RadialRepetitions"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RadialRepetitions)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeTubeDiameter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeTubeDiameter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeHeight3DTorus"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeHeight3DTorus)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "StoolTorusVerticalScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.StoolTorusVerticalScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeSeatThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeSeatThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProjectionAngle"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ProjectionAngle)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeEyeSeparationCriteria"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeEyeSeparationCriteria)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeEyeCornerControlVectorStrength"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeEyeCornerControlVectorStrength)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsGrasshopperMode"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsGrasshopperMode}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "InnerLegOffset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.InnerLegOffset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LegFilletRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LegFilletRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SeatTopFilletRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SeatTopFilletRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsLegsReachTop"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsLegsReachTop}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "CarvingSeparationRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.CarvingSeparationRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasCarvingTetons"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasCarvingTetons}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TetonDiameterRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TetonDiameterRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> StoolAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.StoolAbstract == structInstance {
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

func updateStageSetTable_SofaAbstract_SofaStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "sofa.SofaAbstract"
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
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Width"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Depth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SeatHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ArmrestHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BackrestHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ArmrestWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BackrestThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SpectatorDistance"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SpectatorHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Deformation"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RandomSeed"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsViewFromRightEye"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> SofaAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.SofaStage.GetInstancesByOrder[*sofa.SofaAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.SofaStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.SofaStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_SofaAbstract_SofaStage(probe)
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
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Width"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Width)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Depth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Depth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SeatHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SeatHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ArmrestHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ArmrestHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BackrestHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BackrestHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ArmrestWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ArmrestWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BackrestThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BackrestThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SpectatorDistance"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SpectatorDistance)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SpectatorHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SpectatorHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Deformation"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Deformation)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RandomSeed"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RandomSeed)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsViewFromRightEye"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsViewFromRightEye}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> SofaAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.SofaAbstract == structInstance {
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

func updateStageSetTable_MusicAbstract_MusicStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "music.MusicAbstract"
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
		col.Name = "IsChecked"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PitchHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbOfBeatsInTheme"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BeatsPerSecond"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FirstVoiceShiftX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FirstVoiceShiftY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PitchDifference"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Level"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ActualBeatsTemporalShift"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsMinor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ThemeBinaryEncoding"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "BezierControlLengthRatio"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbPitchLines"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "NbBeatLines"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "OriginX"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "OriginY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ScoreScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowFirstVoice"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowFirstVoiceShiftRight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowSecondVoice"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowSecondVoiceShiftRight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowFirstVoiceNotes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowFirstVoiceNotesShiftRight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowSecondVoiceNotes"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShowSecondVoiceNotesShiftRight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsComposerNodeExpanded"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> MusicAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.MusicStage.GetInstancesByOrder[*music.MusicAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.MusicStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.MusicStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_MusicAbstract_MusicStage(probe)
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
			cell := &table_models.Cell{Name: "IsChecked"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsChecked}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PitchHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.PitchHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbOfBeatsInTheme"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.NbOfBeatsInTheme)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BeatsPerSecond"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BeatsPerSecond)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FirstVoiceShiftX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FirstVoiceShiftX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FirstVoiceShiftY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FirstVoiceShiftY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PitchDifference"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.PitchDifference)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Level"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Level)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ActualBeatsTemporalShift"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.ActualBeatsTemporalShift)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsMinor"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsMinor}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ThemeBinaryEncoding"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.ThemeBinaryEncoding)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "BezierControlLengthRatio"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.BezierControlLengthRatio)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbPitchLines"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.NbPitchLines)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "NbBeatLines"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.NbBeatLines)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "OriginX"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.OriginX)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "OriginY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.OriginY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ScoreScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ScoreScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowFirstVoice"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowFirstVoice}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowFirstVoiceShiftRight"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowFirstVoiceShiftRight}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowSecondVoice"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowSecondVoice}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowSecondVoiceShiftRight"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowSecondVoiceShiftRight}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowFirstVoiceNotes"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowFirstVoiceNotes}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowFirstVoiceNotesShiftRight"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowFirstVoiceNotesShiftRight}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowSecondVoiceNotes"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowSecondVoiceNotes}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShowSecondVoiceNotesShiftRight"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.ShowSecondVoiceNotesShiftRight}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsComposerNodeExpanded"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsComposerNodeExpanded}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> MusicAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.MusicAbstract == structInstance {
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

func updateStageSetTable_MirrorAbstract_MirrorStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "mirror.MirrorAbstract"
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
		col.Name = "RadialRepetitions"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsReverseChirality"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PetalCount"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LogScaleA"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LogScaleB"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FirstCurveScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TipFilletRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "GapOffset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Thickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Scale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "UseDistinctPetalColor"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SupportAltitude"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SupportBorderWidth"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "SupportBackThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> MirrorAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.MirrorStage.GetInstancesByOrder[*mirror.MirrorAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.MirrorStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.MirrorStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_MirrorAbstract_MirrorStage(probe)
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
			cell := &table_models.Cell{Name: "RadialRepetitions"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RadialRepetitions)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsReverseChirality"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsReverseChirality}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PetalCount"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.PetalCount)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LogScaleA"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LogScaleA)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LogScaleB"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LogScaleB)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FirstCurveScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FirstCurveScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TipFilletRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TipFilletRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "GapOffset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.GapOffset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Thickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Thickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Scale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Scale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "UseDistinctPetalColor"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.UseDistinctPetalColor}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SupportAltitude"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SupportAltitude)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SupportBorderWidth"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SupportBorderWidth)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "SupportBackThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.SupportBackThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> MirrorAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.MirrorAbstract == structInstance {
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

func updateStageSetTable_TableAbstract_LowtableStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "lowtable.TableAbstract"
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
		col.Name = "RadialRepetitions"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsReverseChirality"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExtensionCount"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsStackedMode"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExplosionOffset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "FirstCurveScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TipFilletRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "GapOffset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "TableThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LegsHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LegRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "InnerLegInset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExtLegInset"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Scale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> TableAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.LowtableStage.GetInstancesByOrder[*lowtable.TableAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.LowtableStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.LowtableStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_TableAbstract_LowtableStage(probe)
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
			cell := &table_models.Cell{Name: "RadialRepetitions"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RadialRepetitions)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsReverseChirality"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsReverseChirality}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExtensionCount"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.ExtensionCount)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsStackedMode"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsStackedMode}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExplosionOffset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ExplosionOffset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "FirstCurveScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.FirstCurveScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TipFilletRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TipFilletRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "GapOffset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.GapOffset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "TableThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.TableThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LegsHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LegsHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LegRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LegRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "InnerLegInset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.InnerLegInset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExtLegInset"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ExtLegInset)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Scale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Scale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> TableAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.TableAbstract == structInstance {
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

func updateStageSetTable_ClockLegacyAbstract_ClocklegacyStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "clocklegacy.ClockLegacyAbstract"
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
		col.Name = "RadialRepetitions"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeTubeDiameter"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeHeight3DTorus"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ClockTorusVerticalScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "RelativeHeight"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ProjectionAngle"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> ClockLegacyAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ClocklegacyStage.GetInstancesByOrder[*clocklegacy.ClockLegacyAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ClocklegacyStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.ClocklegacyStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ClockLegacyAbstract_ClocklegacyStage(probe)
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
			cell := &table_models.Cell{Name: "RadialRepetitions"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RadialRepetitions)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeTubeDiameter"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeTubeDiameter)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeHeight3DTorus"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeHeight3DTorus)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ClockTorusVerticalScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ClockTorusVerticalScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "RelativeHeight"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.RelativeHeight)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ProjectionAngle"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ProjectionAngle)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> ClockLegacyAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.ClockLegacyAbstract == structInstance {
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

func updateStageSetTable_ClockAbstract_ClockStage(probe *Probe) {
	probe.tableStage.Reset()

	tbl := new(table_models.Table)
	tbl.Name = "clock.ClockAbstract"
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
		col.Name = "RadialRepetitions"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "IsReverseChirality"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Transparency"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Hour"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Minute"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ZeroHourAngle"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "Scale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MinutePlateScale"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ExtentExtraSpace"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HourHoleRadialPos"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HourHoleRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MinuteHoleRadialPos"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "MinuteHoleRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "ShaftRadius"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "PlateThickness"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "LayerSpacing"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasHangingKeyhole"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HangingBumpTipY"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HangingBumpDiamMM"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "HasCurvedVCutout"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VCutoutHalfAngleDeg"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "VCutoutConvexity"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}
	{
		col := new(table_models.DisplayedColumn)
		col.Name = "(models.PlantAbstract) -> ClockAbstract"
		tbl.DisplayedColumns = append(tbl.DisplayedColumns, col)
	}

	instances := probe.stageOfInterest.ClockStage.GetInstancesByOrder[*clock.ClockAbstract]()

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
		cellID.CellInt = &table_models.CellInt{Value: int(probe.stageOfInterest.ClockStage.GetOrder(structInstance))}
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
				_captured.UnstageVoid(probe.stageOfInterest.ClockStage)
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				updateStageSetTable_ClockAbstract_ClockStage(probe)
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
			cell := &table_models.Cell{Name: "RadialRepetitions"}
			cell.CellInt = &table_models.CellInt{Value: int(structInstance.RadialRepetitions)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "IsReverseChirality"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.IsReverseChirality}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Transparency"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Transparency)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Hour"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Hour)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Minute"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Minute)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ZeroHourAngle"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ZeroHourAngle)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "Scale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.Scale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MinutePlateScale"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.MinutePlateScale)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ExtentExtraSpace"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ExtentExtraSpace)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HourHoleRadialPos"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.HourHoleRadialPos)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HourHoleRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.HourHoleRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MinuteHoleRadialPos"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.MinuteHoleRadialPos)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "MinuteHoleRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.MinuteHoleRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "ShaftRadius"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.ShaftRadius)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "PlateThickness"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.PlateThickness)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "LayerSpacing"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.LayerSpacing)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasHangingKeyhole"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasHangingKeyhole}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HangingBumpTipY"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.HangingBumpTipY)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HangingBumpDiamMM"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.HangingBumpDiamMM)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "HasCurvedVCutout"}
			cell.CellBool = &table_models.CellBoolean{Value: structInstance.HasCurvedVCutout}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VCutoutHalfAngleDeg"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.VCutoutHalfAngleDeg)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "VCutoutConvexity"}
			cell.CellFloat64 = &table_models.CellFloat64{Value: float64(structInstance.VCutoutConvexity)}
			row.Cells = append(row.Cells, cell)
		}

		{
			cell := &table_models.Cell{Name: "(models.PlantAbstract) -> ClockAbstract"}
			var refNames []string
			for src := range probe.stageOfInterest.PlantAbstracts {
				if src.ClockAbstract == structInstance {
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


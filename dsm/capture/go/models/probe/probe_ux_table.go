// generated code - do not edit
package probe

import (
	"fmt"
	"sort"
	"time"

	table_models "github.com/fullstack-lang/gong/lib/table/go/models"
	tree_buttons "github.com/fullstack-lang/gong/lib/tree/go/buttons"

	"github.com/fullstack-lang/maticons/maticons"

	"github.com/fullstack-lang/gong/dsm/capture/go/models"
)

const TableName = "Table"

// update the current table if there is one
func (probe *Probe) ux_table() {
	var tableName string
	for table := range probe.tableStage.Tables {
		tableName = table.Name
	}
	switch tableName {
	// insertion point
	case "AnalysisNeed":
		updateProbeTable[*models.AnalysisNeed](probe)
	case "Concept":
		updateProbeTable[*models.Concept](probe)
	case "ConceptShape":
		updateProbeTable[*models.ConceptShape](probe)
	case "Concern":
		updateProbeTable[*models.Concern](probe)
	case "ConcernCompositionShape":
		updateProbeTable[*models.ConcernCompositionShape](probe)
	case "ConcernInputShape":
		updateProbeTable[*models.ConcernInputShape](probe)
	case "ConcernOutputShape":
		updateProbeTable[*models.ConcernOutputShape](probe)
	case "ConcernShape":
		updateProbeTable[*models.ConcernShape](probe)
	case "ControlPointShape":
		updateProbeTable[*models.ControlPointShape](probe)
	case "Deliverable":
		updateProbeTable[*models.Deliverable](probe)
	case "DeliverableCompositionShape":
		updateProbeTable[*models.DeliverableCompositionShape](probe)
	case "DeliverableConceptShape":
		updateProbeTable[*models.DeliverableConceptShape](probe)
	case "DeliverableShape":
		updateProbeTable[*models.DeliverableShape](probe)
	case "DeliverableViewShape":
		updateProbeTable[*models.DeliverableViewShape](probe)
	case "Diagram":
		updateProbeTable[*models.Diagram](probe)
	case "Library":
		updateProbeTable[*models.Library](probe)
	case "LibraryShape":
		updateProbeTable[*models.LibraryShape](probe)
	case "Note":
		updateProbeTable[*models.Note](probe)
	case "NoteConceptShape":
		updateProbeTable[*models.NoteConceptShape](probe)
	case "NoteDeliverableShape":
		updateProbeTable[*models.NoteDeliverableShape](probe)
	case "NoteShape":
		updateProbeTable[*models.NoteShape](probe)
	case "NoteStakeholderShape":
		updateProbeTable[*models.NoteStakeholderShape](probe)
	case "NoteTaskShape":
		updateProbeTable[*models.NoteTaskShape](probe)
	case "NoteViewShape":
		updateProbeTable[*models.NoteViewShape](probe)
	case "Requirement":
		updateProbeTable[*models.Requirement](probe)
	case "RequirementConceptShape":
		updateProbeTable[*models.RequirementConceptShape](probe)
	case "RequirementConcernShape":
		updateProbeTable[*models.RequirementConcernShape](probe)
	case "RequirementShape":
		updateProbeTable[*models.RequirementShape](probe)
	case "RequirementViewShape":
		updateProbeTable[*models.RequirementViewShape](probe)
	case "Stakeholder":
		updateProbeTable[*models.Stakeholder](probe)
	case "StakeholderCompositionShape":
		updateProbeTable[*models.StakeholderCompositionShape](probe)
	case "StakeholderConcernShape":
		updateProbeTable[*models.StakeholderConcernShape](probe)
	case "StakeholderShape":
		updateProbeTable[*models.StakeholderShape](probe)
	case "SupportLevel":
		updateProbeTable[*models.SupportLevel](probe)
	case "Tool":
		updateProbeTable[*models.Tool](probe)
	case "View":
		updateProbeTable[*models.View](probe)
	case "ViewConceptShape":
		updateProbeTable[*models.ViewConceptShape](probe)
	case "ViewShape":
		updateProbeTable[*models.ViewShape](probe)
	}
}

func updateProbeTable[T models.PointerToGongstruct](
	probe *Probe,
) {
	probe.tableStage.Reset()

	table := new(table_models.Table)
	table.Name = models.GetPointerToGongstructName[T]()
	table.HasColumnSorting = true
	table.HasFiltering = true
	table.HasPaginator = true
	table.HasCheckableRows = probe.bulkDeleteMode
	table.HasBulkDeleteButton = probe.bulkDeleteMode
	table.BulkDeleteButtonTooltip = "Select rows to delete and click to delete them"
	table.HasSaveButton = false

	fields := models.GetFieldsFromPointer[T]()
	reverseFields := models.GetReverseFields[T]()

	if !probe.bulkDeleteMode {
		table.NbOfStickyColumns = 3
	} else {
		table.NbOfStickyColumns = 2
	}

	setOfStructs := (*probe.stageOfInterest.GetInstancesSet[T]())
	sliceOfGongStructsSorted := make([]T, len(setOfStructs))
	i := 0
	for k := range setOfStructs {
		sliceOfGongStructsSorted[i] = k
		i++
	}
	sort.Slice(sliceOfGongStructsSorted, func(i, j int) bool {
		return probe.stageOfInterest.GetOrder(sliceOfGongStructsSorted[i]) <
			probe.stageOfInterest.GetOrder(sliceOfGongStructsSorted[j])
	})

	// add a button for bulk delete
	bulkDeleteModeButton := &table_models.Button{
		Name: "BulkDeleteButton",
		Icon: func() string {
			if probe.bulkDeleteMode {
				return string(maticons.BUTTON_deselect)
			}
			return string(maticons.BUTTON_delete_sweep)
		}(),
		HasToolTip: true,
		ToolTipText: func() string {
			if probe.bulkDeleteMode {
				return "Cancel bulk delete"
			}
			return "Select instances to delete"
		}(),
		ToolTipPosition: table_models.Below,
	}

	bulkDeleteModeButton.OnClick = func() {
		probe.bulkDeleteMode = !probe.bulkDeleteMode
		updateProbeTable[T](probe)
	}
	table.Buttons = append(table.Buttons, bulkDeleteModeButton)

	column := new(table_models.DisplayedColumn)
	column.Name = "ID"
	table.DisplayedColumns = append(table.DisplayedColumns, column)

	if !probe.bulkDeleteMode {
		column = new(table_models.DisplayedColumn)
		column.Name = "Delete"
		table.DisplayedColumns = append(table.DisplayedColumns, column)
	} else {
		table.OnUpdate = func(stage *table_models.Stage, updatedTable *table_models.Table) {
			// log.Println("Table updated, selectedRowIDsForBulkDelete:", updatedTable.BulkDeleteSelectedRowsIDsJson)

			for _, row := range updatedTable.RowsSelectedForBulkDelete {
				cellID := row.Cells[0]
				id := cellID.CellInt.Value
				instance := probe.stageOfInterest.GetInstanceFromOrder[T](uint(id))
				var zeroInstance T
				if instance == zeroInstance {
					continue
				}
				instance.UnstageVoid(probe.stageOfInterest)
			}
			if len(updatedTable.RowsSelectedForBulkDelete) > 0 {
				// after a delete of an instance, the stage might be dirty if a pointer or a slice of pointer
				// reference the deleted instance.
				// therefore, it is mandatory to clean the stage of interest
				probe.bulkDeleteMode = false
				probe.stageOfInterest.Clean()
				probe.stageOfInterest.Commit()
				probe.Refresh()
			}

			probe.stageOfInterest.Commit()
		}
	}

	for _, fieldName := range fields {
		column := new(table_models.DisplayedColumn)
		column.Name = fieldName.Name
		table.DisplayedColumns = append(table.DisplayedColumns, column)
	}
	for _, reverseField := range reverseFields {
		column := new(table_models.DisplayedColumn)
		column.Name = "(" + reverseField.GongstructName + ") -> " + reverseField.Fieldname
		table.DisplayedColumns = append(table.DisplayedColumns, column)
	}

	fieldIndex := 0
	for _, structInstance := range sliceOfGongStructsSorted {
		row := new(table_models.Row)
		value := models.GetFieldStringValueFromPointer(structInstance, "Name", probe.stageOfInterest)
		row.Name = value.GetValueString()

		updater := NewRowUpdate(structInstance, probe)
		updater.Instance = structInstance
		row.Impl = updater

		table.Rows = append(table.Rows, row)

		cell := &table_models.Cell{
			Name: "ID",
		}
		row.Cells = append(row.Cells, cell)
		cellInt := &table_models.CellInt{
			Name: "ID",
			Value: int(probe.stageOfInterest.GetOrder(
				structInstance,
			)),
		}
		cell.CellInt = cellInt

		if !probe.bulkDeleteMode {
			cell = &table_models.Cell{
				Name: "Delete Icon",
			}
			row.Cells = append(row.Cells, cell)
			cellIcon := &table_models.CellIcon{
				Name: fmt.Sprintf("Delete Icon %d", probe.stageOfInterest.GetOrder(
					structInstance,
				)),
				Icon:                string(maticons.BUTTON_delete),
				NeedsConfirmation:   true,
				ConfirmationMessage: "Do you confirm tou want to delete this instance ?",
			}
			cellIcon.Impl = &table_models.FunctionalCellIconProxy{
				OnUpdated: func(stage *table_models.Stage, cellIcon, updatedCellIcon *table_models.CellIcon) {
					structInstance.UnstageVoid(probe.stageOfInterest)

					// after a delete of an instance, the stage might be dirty if a pointer or a slice of pointer
					// reference the deleted instance.
					// therefore, it is mandatory to clean the stage of interest
					probe.stageOfInterest.Clean()
					probe.stageOfInterest.Commit()

					updateProbeTable[T](probe)
					probe.ux_tree()
				},
			}
			cell.CellIcon = cellIcon
		}

		for _, fieldName := range fields {
			value := models.GetFieldStringValueFromPointer(structInstance, fieldName.Name, probe.stageOfInterest)
			name := fmt.Sprintf("%d", fieldIndex) + " " + value.GetValueString()
			fieldIndex++
			// log.Println(fieldName, value)
			cell := &table_models.Cell{
				Name: name,
			}
			row.Cells = append(row.Cells, cell)

			switch value.GongFieldValueType {
			case models.GongFieldValueTypeInt:
				cellInt := &table_models.CellInt{
					Name:  name,
					Value: value.GetValueInt(),
				}
				cell.CellInt = cellInt
			case models.GongFieldValueTypeFloat:
				cellFloat := &table_models.CellFloat64{
					Name:  name,
					Value: value.GetValueFloat(),
				}
				cell.CellFloat64 = cellFloat
			case models.GongFieldValueTypeBool:
				cellBool := &table_models.CellBoolean{
					Name:  name,
					Value: value.GetValueBool(),
				}
				cell.CellBool = cellBool
			default:
				cellString := &table_models.CellString{
					Name:  name,
					Value: value.GetValueString(),
				}
				cell.CellString = cellString

			}
		}
		for _, reverseField := range reverseFields {

			value := structInstance.GongGetReverseFieldOwnerName(
				probe.stageOfInterest,
				&reverseField)
			name := fmt.Sprintf("%d", fieldIndex) + " " + value
			fieldIndex++
			// log.Println(fieldName, value)
			cell := &table_models.Cell{
				Name: name,
			}
			row.Cells = append(row.Cells, cell)

			cellString := &table_models.CellString{
				Name:  name,
				Value: value,
			}
			cell.CellString = cellString
		}
	}

	probe.tableStage.StageBranch(table)

	probe.tableStage.Commit()
}

func NewRowUpdate[T models.PointerToGongstruct](
	Instance T,
	probe *Probe,
) (rowUpdate *RowUpdate[T]) {
	rowUpdate = new(RowUpdate[T])
	rowUpdate.Instance = Instance
	rowUpdate.probe = probe
	return
}

type RowUpdate[T models.PointerToGongstruct] struct {
	Instance T
	probe    *Probe
}

func (rowUpdate *RowUpdate[T]) RowUpdated(stage *table_models.Stage, row, updatedRow *table_models.Row) {
	// log.Println("RowUpdate: RowUpdated", updatedRow.Name)

	FillUpFormFromGongstruct(rowUpdate.Instance, rowUpdate.probe)
}

func (probe *Probe) UpdateAndCommitNotificationTable() {
	probe.notificationTableStage.Reset()

	table := new(table_models.Table)
	table.Name = TableName
	table.HasColumnSorting = true
	table.HasFiltering = true
	table.HasPaginator = true
	table.HasCheckableRows = false
	table.HasSaveButton = false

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
	table.Buttons = append(table.Buttons, notificationsResetButton)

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
	table.Buttons = append(table.Buttons, notificationsDownloadCSVButton)

	column := new(table_models.DisplayedColumn)
	column.Name = "Date"
	table.DisplayedColumns = append(table.DisplayedColumns, column)

	column = new(table_models.DisplayedColumn)
	column.Name = "Message"
	table.DisplayedColumns = append(table.DisplayedColumns, column)

	// sort notifications by date
	sort.Slice(probe.notification, func(i, j int) bool {
		return probe.notification[i].Date.After(probe.notification[j].Date)
	})

	for _, notification := range probe.notification {
		row := new(table_models.Row)
		table.Rows = append(table.Rows, row)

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

	probe.notificationTableStage.StageBranch(table)

	probe.notificationTableStage.Commit()
}

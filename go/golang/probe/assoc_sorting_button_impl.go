package probe

const NewOnSortingEditonTemplate = `// generated code - do not edit
package probe

import (
	"fmt"
	"sort"

	gongtable_fullstack "github.com/fullstack-lang/gong/lib/table/go/fullstack"
	table "github.com/fullstack-lang/gong/lib/table/go/models"

	"{{PkgPathRoot}}/models"
)

func NewOnSortingEditon[InstanceType models.PointerToGongstruct, FieldType models.PointerToGongstruct](
	instance InstanceType,
	field *[]FieldType,
	probe *Probe,
) (onSortingEdition *OnSortingEditon[InstanceType, FieldType]) {

	onSortingEdition = new(OnSortingEditon[InstanceType, FieldType])

	onSortingEdition.probe = probe
	onSortingEdition.instance = instance
	onSortingEdition.field = field

	return
}

type OnSortingEditon[InstanceType models.PointerToGongstruct, FieldType models.PointerToGongstruct] struct {
	instance InstanceType
	field    *[]FieldType
	probe    *Probe
}

func (onSortingEditon *OnSortingEditon[InstanceType, FieldType]) OnButtonPressed() {

	tableStackName := onSortingEditon.probe.formStage.GetName() +
		string(table.StackNamePostFixForTableForAssociationSorting)

	// tableStackName supposed to be "test-form-table"
	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(onSortingEditon.probe.r, tableStackName)

	selectedInstancesTable := new(table.Table).Stage(tableStageForSelection)
	selectedInstancesTable.Name = string(table.TableSortExtraName)
	selectedInstancesTable.HasColumnSorting = false
	selectedInstancesTable.HasFiltering = false
	selectedInstancesTable.HasPaginator = false
	selectedInstancesTable.HasCheckableRows = false
	selectedInstancesTable.HasSaveButton = true
	selectedInstancesTable.SaveButtonLabel = "Close form"
	selectedInstancesTable.CanDragDropRows = true

	// add a column for the ID
	selectedInstancesTable.DisplayedColumns = append(selectedInstancesTable.DisplayedColumns, (&table.DisplayedColumn{
		Name: "ID",
	}).Stage(tableStageForSelection))

	for _, fieldName := range models.GetFieldsFromPointer[FieldType]() {
		column := new(table.DisplayedColumn).Stage(tableStageForSelection)
		column.Name = fieldName.Name
		selectedInstancesTable.DisplayedColumns = append(selectedInstancesTable.DisplayedColumns, column)
	}

	instanceSet := *onSortingEditon.probe.stageOfInterest.GetInstancesSet[FieldType]()
	instances := make([]FieldType, 0)
	for instance := range instanceSet {
		instances = append(instances, instance)
	}
	sort.Slice(instances[:], func(i, j int) bool {
		instancei := instances[i]
		instancej := instances[j]
		instancei_order := onSortingEditon.probe.stageOfInterest.GetOrder(instancei)
		instnacej_order := onSortingEditon.probe.stageOfInterest.GetOrder(instancej)
		return instancei_order < instnacej_order
	})
	map_RowID_instance := make(map[*table.Row]FieldType)
	for _, instance := range instances {
		row := new(table.Row).Stage(tableStageForSelection)
		row.Name = instance.GetName()
		map_RowID_instance[row] = instance
		selectedInstancesTable.Rows = append(selectedInstancesTable.Rows, row)

		cell := (&table.Cell{
			Name: "ID",
		}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cell)
		cellInt := (&table.CellInt{
			Name: "ID",
			Value: int(onSortingEditon.probe.stageOfInterest.GetOrder(
				instance,
			)),
		}).Stage(tableStageForSelection)
		cell.CellInt = cellInt

		for _, fieldName := range models.GetFieldsFromPointer[FieldType]() {
			cell := new(table.Cell).Stage(tableStageForSelection)
			cell.Name = fmt.Sprintf("Row %s - Column %s", instance.GetName(), fieldName)

			cellString := new(table.CellString).Stage(tableStageForSelection)
			value := models.GetFieldStringValueFromPointer(instance, fieldName.Name, onSortingEditon.probe.stageOfInterest)
			cellString.Name = value.GetValueString()
			cellString.Value = cellString.Name
			cell.CellString = cellString

			row.Cells = append(row.Cells, cell)
		}
	}

	tableStageForSelection.Commit()
}

func NewOnInterfaceSortingEdition[InstanceType models.PointerToGongstruct, FieldType any](
	instance InstanceType,
	field *[]FieldType,
	getCandidates func(*models.Stage) []FieldType,
	probe *Probe,
) *OnInterfaceSortingEdition[InstanceType, FieldType] {
	return &OnInterfaceSortingEdition[InstanceType, FieldType]{
		instance:      instance,
		field:         field,
		getCandidates: getCandidates,
		probe:         probe,
	}
}

type OnInterfaceSortingEdition[InstanceType models.PointerToGongstruct, FieldType any] struct {
	instance      InstanceType
	field         *[]FieldType
	getCandidates func(*models.Stage) []FieldType
	probe         *Probe
}

func (onSortingEdition *OnInterfaceSortingEdition[InstanceType, FieldType]) OnButtonPressed() {
	tableStackName := onSortingEdition.probe.formStage.GetName() +
		string(table.StackNamePostFixForTableForAssociationSorting)

	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(onSortingEdition.probe.r, tableStackName)
	tableStageForSelection.Reset()

	selectedInstancesTable := new(table.Table).Stage(tableStageForSelection)
	selectedInstancesTable.Name = string(table.TableSortExtraName)
	selectedInstancesTable.HasColumnSorting = false
	selectedInstancesTable.HasFiltering = false
	selectedInstancesTable.HasPaginator = false
	selectedInstancesTable.HasCheckableRows = false
	selectedInstancesTable.HasSaveButton = true
	selectedInstancesTable.SaveButtonLabel = "Close form"
	selectedInstancesTable.CanDragDropRows = true

	for _, colName := range []string{"ID", "Type", "Name"} {
		col := new(table.DisplayedColumn).Stage(tableStageForSelection)
		col.Name = colName
		selectedInstancesTable.DisplayedColumns = append(selectedInstancesTable.DisplayedColumns, col)
	}

	candidates := onSortingEdition.getCandidates(onSortingEdition.probe.stageOfInterest)
	for _, cand := range candidates {
		inst, ok := models.GongUnwrapInterface(cand)
		if !ok {
			continue
		}
		row := new(table.Row).Stage(tableStageForSelection)
		row.Name = inst.GetName()
		selectedInstancesTable.Rows = append(selectedInstancesTable.Rows, row)

		cellID := (&table.Cell{Name: "ID"}).Stage(tableStageForSelection)
		cellID.CellInt = (&table.CellInt{
			Name:  "ID",
			Value: int(onSortingEdition.probe.stageOfInterest.GetOrder(inst)),
		}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellID)

		cellType := (&table.Cell{Name: "Type"}).Stage(tableStageForSelection)
		cellType.CellString = (&table.CellString{
			Name:  inst.GongGetGongstructName(),
			Value: inst.GongGetGongstructName(),
		}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellType)

		cellName := (&table.Cell{Name: "Name"}).Stage(tableStageForSelection)
		cellName.CellString = (&table.CellString{
			Name:  inst.GetName(),
			Value: inst.GetName(),
		}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellName)
	}

	tableStageForSelection.Commit()
}
`

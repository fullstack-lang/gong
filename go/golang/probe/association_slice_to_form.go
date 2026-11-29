package probe

const AssociationSliceToFormTemplate = `// generated code - do not edit
package probe

import (
	"fmt"
	"log"
	"sort"

	gongtable_fullstack "github.com/fullstack-lang/gong/lib/table/go/fullstack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	table "github.com/fullstack-lang/gong/lib/table/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"{{PkgPathRoot}}/models"
)

// EncodeIntSliceToString encodes a slice of integers into a JSON string.
var EncodeIntSliceToString = gongprobe.EncodeIntSliceToString

// DecodeStringToIntSlice decodes a JSON string into a slice of integers.
var DecodeStringToIntSlice = gongprobe.DecodeStringToIntSlice

func GetMap_ID_RowID[FieldType models.PointerToGongstruct](stageOfInterest *models.Stage) (map_ID_rowID map[uint]int) {
	map_ID_rowID = make(map[uint]int)
	{
		orderedByIdInstance := stageOfInterest.GetInstancesByOrder[FieldType]()
		for rowID, instance := range orderedByIdInstance {
			id := stageOfInterest.GetOrder(instance)
			map_ID_rowID[id] = rowID
		}
	}
	return
}

func GetMap_RowID_ID[FieldType models.PointerToGongstruct](stageOfInterest *models.Stage) (map_RowID_ID map[int]uint) {
	map_RowID_ID = make(map[int]uint)
	{
		orderedByIdInstance := stageOfInterest.GetInstancesByOrder[FieldType]()
		for rowID, instance := range orderedByIdInstance {
			id := stageOfInterest.GetOrder(instance)
			map_RowID_ID[rowID] = id
		}
	}
	return
}

// AssociationSliceToForm add a form div with 2 buttons
// - one for selection
// - one for sorting
func AssociationSliceToForm[InstanceType models.PointerToGongstruct, FieldType models.PointerToGongstruct](
	fieldName string,
	instance InstanceType,
	field *[]FieldType,
	formGroup *form.FormGroup,
	probe *Probe,
) {

	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	map_ID_RowID := GetMap_ID_RowID[FieldType](probe.stageOfInterest)

	rowIDsOfInstancesInField := make([]uint, 0)
	{
		for _, instance := range *field {
			id := probe.stageOfInterest.GetOrder(instance)
			rowIDsOfInstancesInField = append(rowIDsOfInstancesInField,
				uint(map_ID_RowID[id]))
		}
	}

	storage, err := EncodeIntSliceToString(rowIDsOfInstancesInField)
	if err != nil {
		log.Panic("Unable to encode association")
	}

	formEditAssocButton := (&form.FormEditAssocButton{
		Name:                fieldName,
		Label:               fieldName,
		AssociationStorage:  storage,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit list of the instances of " + models.GetPointerToGongstructName[FieldType]() + " associated to this field",
	}).Stage(probe.formStage)
	formDiv.FormEditAssocButton = formEditAssocButton
	onAssocEditon := NewOnAssocEditon(instance, field, probe)
	formEditAssocButton.OnAssocEditon = onAssocEditon

	formSortAssocButton := (&form.FormSortAssocButton{
		Name:                fieldName,
		Label:               fieldName,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit order within the list instances of " + models.GetPointerToGongstructName[FieldType]() + " associated to this field",
		FormEditAssocButton: formEditAssocButton,
	}).Stage(probe.formStage)
	formDiv.FormSortAssocButton = formSortAssocButton
	onSortingEditon := NewOnSortingEditon(instance, field, probe)
	formSortAssocButton.OnSortEdition = onSortingEditon

}

type OnAssocEditon[InstanceType models.PointerToGongstruct, FieldType models.PointerToGongstruct] struct {
	instance InstanceType
	field    *[]FieldType
	probe    *Probe
}

func NewOnAssocEditon[InstanceType models.PointerToGongstruct, FieldType models.PointerToGongstruct](
	instance InstanceType,
	field *[]FieldType,
	probe *Probe,
) (onAssocEdition *OnAssocEditon[InstanceType, FieldType]) {

	onAssocEdition = new(OnAssocEditon[InstanceType, FieldType])
	onAssocEdition.instance = instance
	onAssocEdition.field = field
	onAssocEdition.probe = probe

	return
}

func (onAssocEditon *OnAssocEditon[InstanceType, FieldType]) OnButtonPressed() {

	tableStackName := onAssocEditon.probe.formStage.GetName() + string(table.StackNamePostFixForTableForAssociation)

	// tableStackName supposed to be "test-form-table"
	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(onAssocEditon.probe.r, tableStackName)

	instanceSet := *onAssocEditon.probe.stageOfInterest.GetInstancesSet[FieldType]()
	instanceSlice := make([]FieldType, 0)
	for instance := range instanceSet {
		instanceSlice = append(instanceSlice, instance)
	}

	// we supposed that the table is ordered by ID
	sort.Slice(instanceSlice, func(i, j int) bool {
		idI := onAssocEditon.probe.stageOfInterest.GetOrder(instanceSlice[i])
		idJ := onAssocEditon.probe.stageOfInterest.GetOrder(instanceSlice[j])

		return idI < idJ
	})

	instancesTable := new(table.Table).Stage(tableStageForSelection)
	instancesTable.Name = string(table.TableSelectExtraName)
	instancesTable.HasColumnSorting = true
	instancesTable.HasFiltering = true
	instancesTable.HasPaginator = false
	instancesTable.HasCheckableRows = true
	instancesTable.HasSaveButton = true

	column := new(table.DisplayedColumn).Stage(tableStageForSelection)
	column.Name = "ID"
	instancesTable.DisplayedColumns = append(instancesTable.DisplayedColumns, column)

	for _, fieldName := range models.GetFieldsFromPointer[FieldType]() {
		column := new(table.DisplayedColumn).Stage(tableStageForSelection)
		column.Name = fieldName.Name
		instancesTable.DisplayedColumns = append(instancesTable.DisplayedColumns, column)
	}
	for _, instance := range instanceSlice {
		row := new(table.Row).Stage(tableStageForSelection)
		row.Name = instance.GetName()
		instancesTable.Rows = append(instancesTable.Rows, row)

		cell := (&table.Cell{
			Name: "ID",
		}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cell)
		cellInt := (&table.CellInt{
			Name: "ID",
			Value: int(onAssocEditon.probe.stageOfInterest.GetOrder(
				instance,
			)),
		}).Stage(tableStageForSelection)
		cell.CellInt = cellInt

		for _, fieldName := range models.GetFieldsFromPointer[FieldType]() {
			cell := new(table.Cell).Stage(tableStageForSelection)
			cell.Name = fmt.Sprintf("Row %s - Column %s", instance.GetName(), fieldName)

			cellString := new(table.CellString).Stage(tableStageForSelection)
			value := models.GetFieldStringValueFromPointer(instance, fieldName.Name, onAssocEditon.probe.stageOfInterest)
			cellString.Name = value.GetValueString()
			cellString.Value = cellString.Name
			cell.CellString = cellString

			row.Cells = append(row.Cells, cell)
		}
	}

	tableStageForSelection.Commit()
}

// InterfaceSliceToForm adds selection and drag-drop sorting buttons for a slice-of-interface field
func InterfaceSliceToForm[InstanceType models.PointerToGongstruct, FieldType any](
	fieldName string,
	instance InstanceType,
	field *[]FieldType,
	getCandidates func(*models.Stage) []FieldType,
	interfaceName string,
	formGroup *form.FormGroup,
	probe *Probe,
) {
	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	candidates := getCandidates(probe.stageOfInterest)

	rowIDsOfInstancesInField := make([]uint, 0, len(*field))
	for _, elem := range *field {
		for rowIdx, cand := range candidates {
			if models.GongEqualInterface(cand, elem) {
				rowIDsOfInstancesInField = append(rowIDsOfInstancesInField, uint(rowIdx))
				break
			}
		}
	}

	storage, err := EncodeIntSliceToString(rowIDsOfInstancesInField)
	if err != nil {
		log.Panic("Unable to encode association")
	}

	formEditAssocButton := (&form.FormEditAssocButton{
		Name:                fieldName,
		Label:               fieldName,
		AssociationStorage:  storage,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit list of the instances implementing " + interfaceName + " associated to this field",
	}).Stage(probe.formStage)
	formDiv.FormEditAssocButton = formEditAssocButton
	formEditAssocButton.OnAssocEditon = &OnInterfaceAssocEdition[InstanceType, FieldType]{
		instance:      instance,
		field:         field,
		getCandidates: getCandidates,
		probe:         probe,
	}

	formSortAssocButton := (&form.FormSortAssocButton{
		Name:                fieldName,
		Label:               fieldName,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit order within the list of instances implementing " + interfaceName + " associated to this field",
		FormEditAssocButton: formEditAssocButton,
	}).Stage(probe.formStage)
	formDiv.FormSortAssocButton = formSortAssocButton
	formSortAssocButton.OnSortEdition = NewOnInterfaceSortingEdition(instance, field, getCandidates, probe)
}

type OnInterfaceAssocEdition[InstanceType models.PointerToGongstruct, FieldType any] struct {
	instance      InstanceType
	field         *[]FieldType
	getCandidates func(*models.Stage) []FieldType
	probe         *Probe
}

func (onAssocEdition *OnInterfaceAssocEdition[InstanceType, FieldType]) OnButtonPressed() {
	tableStackName := onAssocEdition.probe.formStage.GetName() + string(table.StackNamePostFixForTableForAssociation)

	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(onAssocEdition.probe.r, tableStackName)
	tableStageForSelection.Reset()

	candidates := onAssocEdition.getCandidates(onAssocEdition.probe.stageOfInterest)

	instancesTable := new(table.Table).Stage(tableStageForSelection)
	instancesTable.Name = string(table.TableSelectExtraName)
	instancesTable.HasColumnSorting = true
	instancesTable.HasFiltering = true
	instancesTable.HasPaginator = false
	instancesTable.HasCheckableRows = true
	instancesTable.HasSaveButton = true

	for _, colName := range []string{"ID", "Type", "Name"} {
		col := new(table.DisplayedColumn).Stage(tableStageForSelection)
		col.Name = colName
		instancesTable.DisplayedColumns = append(instancesTable.DisplayedColumns, col)
	}

	for _, cand := range candidates {
		inst, ok := models.GongUnwrapInterface(cand)
		if !ok {
			continue
		}
		row := new(table.Row).Stage(tableStageForSelection)
		row.Name = inst.GetName()
		instancesTable.Rows = append(instancesTable.Rows, row)

		cellID := (&table.Cell{Name: "ID"}).Stage(tableStageForSelection)
		cellID.CellInt = (&table.CellInt{
			Name:  "ID",
			Value: int(onAssocEdition.probe.stageOfInterest.GetOrder(inst)),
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

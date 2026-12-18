package probe

const AssociationFieldToFormTemplate = `// generated code - do not edit
package probe

import (
	"fmt"
	"log"
	"slices"
	"strings"

	gongtable_fullstack "github.com/fullstack-lang/gong/lib/table/go/fullstack"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	table "github.com/fullstack-lang/gong/lib/table/go/models"

	"{{PkgPathRoot}}/models"
)

func GetAssociationOptionName[FieldType models.PointerToGongstruct](
	instance FieldType,
	stageOfInterest *models.Stage,
	nameCount map[string]int,
) string {
	name := instance.GetName()
	id := stageOfInterest.GetOrder(instance)
	if name == "" {
		return fmt.Sprintf("[Unnamed] (ID: %d)", id)
	}
	if nameCount[name] > 1 {
		return fmt.Sprintf("%s (ID: %d)", name, id)
	}
	return name
}

func sortFormOptionsAlphabetically(options []*form.Option) {
	slices.SortFunc(options, func(a, b *form.Option) int {
		if cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.Name, b.Name)
	})
}

// AssociationFieldToForm will append a div to the form
// with a dropdown (with disambiguated options) and a table picker button
func AssociationFieldToForm[FieldType models.PointerToGongstruct](
	fieldName string, field FieldType, formGroup *form.FormGroup, probe *Probe,
) {

	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)
	formField := (&form.FormField{
		Name:        fieldName,
		Label:       fieldName,
		Placeholder: "",
	}).Stage(probe.formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	formFieldSelect := (&form.FormFieldSelect{
		Name:                 "association",
		CanBeEmpty:           true,
		PreserveInitialOrder: false,
	}).Stage(probe.formStage)
	formField.FormFieldSelect = formFieldSelect

	orderedByIdInstance := probe.stageOfInterest.GetInstancesByOrder[FieldType]()

	nameCount := make(map[string]int)
	for _, instance := range orderedByIdInstance {
		nameCount[instance.GetName()]++
	}

	// generate one option per possible instances for the field
	formField.FormFieldSelect.Options = make([]*form.Option, 0)
	for _, instance := range orderedByIdInstance {
		optionName := GetAssociationOptionName(instance, probe.stageOfInterest, nameCount)
		option := (&form.Option{
			Name: optionName,
		}).Stage(probe.formStage)

		// set up select value if field matches the instance
		if instance == field {
			formFieldSelect.Value = option
		}

		formField.FormFieldSelect.Options =
			append(formField.FormFieldSelect.Options, option)
	}
	sortFormOptionsAlphabetically(formField.FormFieldSelect.Options)

	// table picker button for 1-1 association
	map_ID_RowID := GetMap_ID_RowID[FieldType](probe.stageOfInterest)

	rowIDsOfInstancesInField := make([]uint, 0)
	var zero FieldType
	if field != zero {
		id := probe.stageOfInterest.GetOrder(field)
		if rowID, ok := map_ID_RowID[id]; ok {
			rowIDsOfInstancesInField = append(rowIDsOfInstancesInField, uint(rowID))
		}
	}

	storage, err := EncodeIntSliceToString(rowIDsOfInstancesInField)
	if err != nil {
		log.Panic("Unable to encode association")
	}

	formEditAssocButton := (&form.FormEditAssocButton{
		Name:                fieldName,
		Label:               "",
		AssociationStorage:  storage,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Select " + models.GetPointerToGongstructName[FieldType]() + " from table",
	}).Stage(probe.formStage)
	formDiv.FormEditAssocButton = formEditAssocButton
	onAssocEdition := NewOnAssocEditonSingle(field, probe)
	formEditAssocButton.OnAssocEditon = onAssocEdition
}

type OnAssocEditonSingle[FieldType models.PointerToGongstruct] struct {
	field FieldType
	probe *Probe
}

func NewOnAssocEditonSingle[FieldType models.PointerToGongstruct](
	field FieldType,
	probe *Probe,
) (onAssocEdition *OnAssocEditonSingle[FieldType]) {

	onAssocEdition = new(OnAssocEditonSingle[FieldType])
	onAssocEdition.field = field
	onAssocEdition.probe = probe

	return
}

func (onAssocEdition *OnAssocEditonSingle[FieldType]) OnButtonPressed() {

	tableStackName := onAssocEdition.probe.formStage.GetName() + string(table.StackNamePostFixForTableForAssociation)

	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(onAssocEdition.probe.r, tableStackName)
	tableStageForSelection.Reset()

	instanceSlice := onAssocEdition.probe.stageOfInterest.GetInstancesByOrder[FieldType]()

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
			Value: int(onAssocEdition.probe.stageOfInterest.GetOrder(
				instance,
			)),
		}).Stage(tableStageForSelection)
		cell.CellInt = cellInt

		for _, fieldName := range models.GetFieldsFromPointer[FieldType]() {
			cell := new(table.Cell).Stage(tableStageForSelection)
			cell.Name = fmt.Sprintf("Row %s - Column %s", instance.GetName(), fieldName)

			cellString := new(table.CellString).Stage(tableStageForSelection)
			value := models.GetFieldStringValueFromPointer(instance, fieldName.Name, onAssocEdition.probe.stageOfInterest)
			cellString.Name = value.GetValueString()
			cellString.Value = cellString.Name
			cell.CellString = cellString

			row.Cells = append(row.Cells, cell)
		}
	}

	tableStageForSelection.Commit()
}

func AssociationReverseFieldToForm[OwnerType models.PointerToGongstruct, FieldType models.PointerToGongstruct](
	owner OwnerType,
	fieldName string,
	instance FieldType,
	formGroup *form.FormGroup,
	probe *Probe,
) {

	formDiv := (&form.FormDiv{
		Name: models.GetPointerToGongstructName[OwnerType]() + ":" + fieldName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)
	formField := (&form.FormField{
		Name:        models.GetPointerToGongstructName[OwnerType]() + ":" + fieldName,
		Label:       models.GetPointerToGongstructName[OwnerType]() + ":" + fieldName,
		Placeholder: "",
	}).Stage(probe.formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	formFieldSelect := (&form.FormFieldSelect{
		Name:                 models.GetPointerToGongstructName[OwnerType]() + ":" + fieldName,
		CanBeEmpty:           true,
		PreserveInitialOrder: false,
	}).Stage(probe.formStage)
	formField.FormFieldSelect = formFieldSelect

	orderedByIdInstance := probe.stageOfInterest.GetInstancesByOrder[OwnerType]()

	nameCount := make(map[string]int)
	for _, _instance := range orderedByIdInstance {
		nameCount[_instance.GetName()]++
	}

	// generate one option per possible instances for the field
	formField.FormFieldSelect.Options = make([]*form.Option, 0)
	for _, _instance := range orderedByIdInstance {
		optionName := GetAssociationOptionName(_instance, probe.stageOfInterest, nameCount)
		option := (&form.Option{
			Name: optionName,
		}).Stage(probe.formStage)

		// set up select value if field matches the instance
		var zero OwnerType
		if owner != zero && _instance == owner {
			formFieldSelect.Value = option
		}

		formField.FormFieldSelect.Options =
			append(formField.FormFieldSelect.Options, option)
	}
	sortFormOptionsAlphabetically(formField.FormFieldSelect.Options)
}

func GetInterfaceAssociationOptionName(
	instance models.GongstructIF,
	stageOfInterest *models.Stage,
	typeNameCount map[string]int,
) string {
	typeName := instance.GongGetGongstructName()
	name := instance.GetName()
	id := stageOfInterest.GetOrder(instance)
	if name == "" {
		return fmt.Sprintf("[%s] [Unnamed] (ID: %d)", typeName, id)
	}
	if typeNameCount[typeName+":"+name] > 1 {
		return fmt.Sprintf("[%s] %s (ID: %d)", typeName, name, id)
	}
	return fmt.Sprintf("[%s] %s", typeName, name)
}

// InterfaceFieldToForm appends a dropdown and table picker for a polymorphic scalar GongInterfaceField
func InterfaceFieldToForm[FieldType any](
	fieldName string,
	field FieldType,
	getCandidates func(*models.Stage) []FieldType,
	interfaceName string,
	formGroup *form.FormGroup,
	probe *Probe,
) {
	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	formField := (&form.FormField{
		Name:        fieldName,
		Label:       fieldName,
		Placeholder: "",
	}).Stage(probe.formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	formFieldSelect := (&form.FormFieldSelect{
		Name:                 "association",
		CanBeEmpty:           true,
		PreserveInitialOrder: false,
	}).Stage(probe.formStage)
	formField.FormFieldSelect = formFieldSelect

	candidates := getCandidates(probe.stageOfInterest)

	typeNameCount := make(map[string]int)
	for _, cand := range candidates {
		if inst, ok := models.GongUnwrapInterface(cand); ok {
			typeNameCount[inst.GongGetGongstructName()+":"+inst.GetName()]++
		}
	}

	rowIDsOfInstancesInField := make([]uint, 0)
	formField.FormFieldSelect.Options = make([]*form.Option, 0, len(candidates))
	for rowIdx, cand := range candidates {
		inst, ok := models.GongUnwrapInterface(cand)
		if !ok {
			continue
		}
		optionName := GetInterfaceAssociationOptionName(inst, probe.stageOfInterest, typeNameCount)
		option := (&form.Option{
			Name: optionName,
		}).Stage(probe.formStage)

		if models.GongEqualInterface(cand, field) {
			formFieldSelect.Value = option
			rowIDsOfInstancesInField = append(rowIDsOfInstancesInField, uint(rowIdx))
		}

		formField.FormFieldSelect.Options = append(formField.FormFieldSelect.Options, option)
	}
	sortFormOptionsAlphabetically(formField.FormFieldSelect.Options)

	storage, err := EncodeIntSliceToString(rowIDsOfInstancesInField)
	if err != nil {
		log.Panic("Unable to encode association")
	}

	formEditAssocButton := (&form.FormEditAssocButton{
		Name:                fieldName,
		Label:               "",
		AssociationStorage:  storage,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Select " + interfaceName + " from table",
	}).Stage(probe.formStage)
	formDiv.FormEditAssocButton = formEditAssocButton
	formEditAssocButton.OnAssocEditon = &OnInterfaceAssocEditionSingle[FieldType]{
		getCandidates: getCandidates,
		probe:         probe,
	}
}

type OnInterfaceAssocEditionSingle[FieldType any] struct {
	getCandidates func(*models.Stage) []FieldType
	probe         *Probe
}

func (onAssocEdition *OnInterfaceAssocEditionSingle[FieldType]) OnButtonPressed() {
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

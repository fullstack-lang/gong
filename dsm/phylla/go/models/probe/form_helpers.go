// generated code - do not edit
package probe

import (
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
	"time"

	gongtable_fullstack "github.com/fullstack-lang/gong/lib/table/go/fullstack"
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	table "github.com/fullstack-lang/gong/lib/table/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"
)

// StageSetUnwrapNamed extracts GetName() from a non-nil interface value without reflect
func StageSetUnwrapNamed(v any) (string, bool) {
	if v == nil {
		return "", false
	}
	if named, ok := v.(interface{ GetName() string }); ok {
		return named.GetName(), true
	}
	return "", false
}

// StageSetBasicFieldtoForm appends a basic field to the form
func StageSetBasicFieldtoForm(
	fieldName string,
	field any,
	formStage *form.Stage,
	formGroup *form.FormGroup,
) {
	StageSetBasicFieldtoFormWithOptions(fieldName, field, formStage, formGroup, false, false, 0, false, 0, false)
}

// StageSetBasicFieldtoFormWithOptions appends a basic field to the form with formatting directives
func StageSetBasicFieldtoFormWithOptions(
	fieldName string,
	field any,
	formStage *form.Stage,
	formGroup *form.FormGroup,
	isTextArea bool,
	isBespokeWidth bool,
	bespokeWidth int,
	isBespokeHeight bool,
	bespokeHeight int,
	isTimeFormOnly bool,
) {
	switch fieldVal := field.(type) {
	case string:
		gongprobe.BasicFieldtoForm(fieldName, fieldVal, formStage, formGroup,
			isTextArea, isBespokeWidth, bespokeWidth, isBespokeHeight, bespokeHeight, isTimeFormOnly)
		return
	case bool:
		gongprobe.BasicFieldtoForm(fieldName, fieldVal, formStage, formGroup,
			isTextArea, isBespokeWidth, bespokeWidth, isBespokeHeight, bespokeHeight, isTimeFormOnly)
		return
	case int:
		gongprobe.BasicFieldtoForm(fieldName, fieldVal, formStage, formGroup,
			isTextArea, isBespokeWidth, bespokeWidth, isBespokeHeight, bespokeHeight, isTimeFormOnly)
		return
	case float64:
		gongprobe.BasicFieldtoForm(fieldName, fieldVal, formStage, formGroup,
			isTextArea, isBespokeWidth, bespokeWidth, isBespokeHeight, bespokeHeight, isTimeFormOnly)
		return
	case time.Time:
		gongprobe.BasicFieldtoForm(fieldName, fieldVal, formStage, formGroup,
			isTextArea, isBespokeWidth, bespokeWidth, isBespokeHeight, bespokeHeight, isTimeFormOnly)
		return
	case time.Duration:
		gongprobe.BasicFieldtoForm(fieldName, fieldVal, formStage, formGroup,
			isTextArea, isBespokeWidth, bespokeWidth, isBespokeHeight, bespokeHeight, isTimeFormOnly)
		return
	}

	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	formField := (&form.FormField{
		Name:             fieldName,
		Label:            fieldName,
		Placeholder:      "",
		HasBespokeWidth:  isBespokeWidth,
		BespokeWidthPx:   bespokeWidth,
		HasBespokeHeight: isBespokeHeight,
		BespokeHeightPx:  bespokeHeight,
	}).Stage(formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	switch fieldVal := field.(type) {
	case int8:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case int16:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case int32:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case int64:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case uint:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case uint8:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case uint16:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case uint32:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case uint64:
		formField.FormFieldInt = (&form.FormFieldInt{
			Name:  "int",
			Value: int(fieldVal),
		}).Stage(formStage)
	case float32:
		formField.FormFieldFloat64 = (&form.FormFieldFloat64{
			Name:  "float",
			Value: float64(fieldVal),
		}).Stage(formStage)
	default:
		formField.FormFieldString = (&form.FormFieldString{
			Name:       "string",
			Value:      fmt.Sprintf("%v", fieldVal),
			IsTextArea: isTextArea,
		}).Stage(formStage)
	}
}

// StageSetAssociationFieldToForm appends a FormFieldSelect dropdown for a pointer field
func StageSetAssociationFieldToForm[T interface {
	GetName() string
	comparable
}](
	fieldName string,
	field T,
	formGroup *form.FormGroup,
	instancesSet *map[T]struct{},
	formStage *form.Stage,
) {
	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	formField := (&form.FormField{
		Name:        fieldName,
		Label:       fieldName,
		Placeholder: "",
	}).Stage(formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	formFieldSelect := (&form.FormFieldSelect{
		Name:                 "association",
		CanBeEmpty:           true,
		PreserveInitialOrder: true,
	}).Stage(formStage)
	formField.FormFieldSelect = formFieldSelect

	formFieldSelect.Options = make([]*form.Option, 0)
	if instancesSet != nil {
		instancesSorted := make([]T, 0, len(*instancesSet))
		for inst := range *instancesSet {
			instancesSorted = append(instancesSorted, inst)
		}
		sort.Slice(instancesSorted, func(i, j int) bool {
			return instancesSorted[i].GetName() < instancesSorted[j].GetName()
		})
		nameCount := make(map[string]int)
		for _, inst := range instancesSorted {
			nameCount[inst.GetName()]++
		}
		for i, instance := range instancesSorted {
			optName := instance.GetName()
			if optName == "" {
				optName = fmt.Sprintf("[Unnamed] (#%d)", i+1)
			} else if nameCount[optName] > 1 {
				optName = fmt.Sprintf("%s (#%d)", optName, i+1)
			}
			option := (&form.Option{
				Name: optName,
			}).Stage(formStage)

			if instance == field {
				formFieldSelect.Value = option
			}
			formFieldSelect.Options = append(formFieldSelect.Options, option)
		}
	}
}

// StageSetFormDivSelectFieldToField updates a pointer field from the selected dropdown option
func StageSetFormDivSelectFieldToField[T interface {
	GetName() string
	comparable
}](
	field *T,
	instancesSet *map[T]struct{},
	formDiv *form.FormDiv,
) {
	if len(formDiv.FormFields) == 0 || formDiv.FormFields[0].FormFieldSelect == nil || formDiv.FormFields[0].FormFieldSelect.Value == nil {
		var zero T
		*field = zero
		return
	}
	selectedName := formDiv.FormFields[0].FormFieldSelect.Value.GetName()
	var zero T
	*field = zero
	if instancesSet != nil {
		instancesSorted := make([]T, 0, len(*instancesSet))
		for inst := range *instancesSet {
			instancesSorted = append(instancesSorted, inst)
		}
		sort.Slice(instancesSorted, func(i, j int) bool {
			return instancesSorted[i].GetName() < instancesSorted[j].GetName()
		})
		nameCount := make(map[string]int)
		for _, inst := range instancesSorted {
			nameCount[inst.GetName()]++
		}
		for i, inst := range instancesSorted {
			optName := inst.GetName()
			if optName == "" {
				optName = fmt.Sprintf("[Unnamed] (#%d)", i+1)
			} else if nameCount[optName] > 1 {
				optName = fmt.Sprintf("%s (#%d)", optName, i+1)
			}
			if optName == selectedName {
				*field = inst
				return
			}
		}
	}
}

// StageSetAssociationSliceToForm appends selection and drag-drop sorting buttons for a slice-of-pointers field
// (supporting both intra-stage and cross-stage associations).
func StageSetAssociationSliceToForm[T interface {
	GetName() string
	comparable
}](
	fieldName string,
	field *[]T,
	getCandidates func() []T,
	targetTypeLabel string,
	formGroup *form.FormGroup,
	probe *Probe,
) {
	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	candidates := getCandidates()
	rowIDs := make([]uint, 0, len(*field))
	for _, elem := range *field {
		for idx, cand := range candidates {
			if cand == elem {
				rowIDs = append(rowIDs, uint(idx))
				break
			}
		}
	}

	storage, err := gongprobe.EncodeIntSliceToString(rowIDs)
	if err != nil {
		log.Panic("Unable to encode association")
	}

	formEditAssocButton := (&form.FormEditAssocButton{
		Name:                fieldName,
		Label:               fieldName,
		AssociationStorage:  storage,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit list of instances of " + targetTypeLabel + " associated to this field",
	}).Stage(probe.formStage)
	formDiv.FormEditAssocButton = formEditAssocButton
	formEditAssocButton.OnAssocEditon = &stageSetOnAssocEdition[T]{
		getCandidates: getCandidates,
		typeLabel:     targetTypeLabel,
		probe:         probe,
	}

	formSortAssocButton := (&form.FormSortAssocButton{
		Name:                fieldName,
		Label:               fieldName,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit order within the list of instances of " + targetTypeLabel + " associated to this field",
		FormEditAssocButton: formEditAssocButton,
	}).Stage(probe.formStage)
	formDiv.FormSortAssocButton = formSortAssocButton
	formSortAssocButton.OnSortEdition = &stageSetOnSortingEdition[T]{
		getCandidates: getCandidates,
		typeLabel:     targetTypeLabel,
		probe:         probe,
	}
}

type stageSetOnAssocEdition[T interface {
	GetName() string
	comparable
}] struct {
	getCandidates func() []T
	typeLabel     string
	probe         *Probe
}

func (e *stageSetOnAssocEdition[T]) OnButtonPressed() {
	tableStackName := e.probe.formStage.GetName() + string(table.StackNamePostFixForTableForAssociation)
	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(e.probe.r, tableStackName)
	tableStageForSelection.Reset()

	candidates := e.getCandidates()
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

	for idx, cand := range candidates {
		row := new(table.Row).Stage(tableStageForSelection)
		row.Name = cand.GetName()
		instancesTable.Rows = append(instancesTable.Rows, row)

		cellID := (&table.Cell{Name: "ID"}).Stage(tableStageForSelection)
		cellID.CellInt = (&table.CellInt{Name: "ID", Value: idx}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellID)

		cellType := (&table.Cell{Name: "Type"}).Stage(tableStageForSelection)
		cellType.CellString = (&table.CellString{Name: e.typeLabel, Value: e.typeLabel}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellType)

		cellName := (&table.Cell{Name: "Name"}).Stage(tableStageForSelection)
		cellName.CellString = (&table.CellString{Name: cand.GetName(), Value: cand.GetName()}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellName)
	}

	tableStageForSelection.Commit()
}

type stageSetOnSortingEdition[T interface {
	GetName() string
	comparable
}] struct {
	getCandidates func() []T
	typeLabel     string
	probe         *Probe
}

func (e *stageSetOnSortingEdition[T]) OnButtonPressed() {
	tableStackName := e.probe.formStage.GetName() + string(table.StackNamePostFixForTableForAssociationSorting)
	tableStageForSelection, _ := gongtable_fullstack.NewStackInstance(e.probe.r, tableStackName)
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

	candidates := e.getCandidates()
	for idx, cand := range candidates {
		row := new(table.Row).Stage(tableStageForSelection)
		row.Name = cand.GetName()
		selectedInstancesTable.Rows = append(selectedInstancesTable.Rows, row)

		cellID := (&table.Cell{Name: "ID"}).Stage(tableStageForSelection)
		cellID.CellInt = (&table.CellInt{Name: "ID", Value: idx}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellID)

		cellType := (&table.Cell{Name: "Type"}).Stage(tableStageForSelection)
		cellType.CellString = (&table.CellString{Name: e.typeLabel, Value: e.typeLabel}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellType)

		cellName := (&table.Cell{Name: "Name"}).Stage(tableStageForSelection)
		cellName.CellString = (&table.CellString{Name: cand.GetName(), Value: cand.GetName()}).Stage(tableStageForSelection)
		row.Cells = append(row.Cells, cellName)
	}

	tableStageForSelection.Commit()
}

// StageSetFormDivSliceOfPointersToField updates a slice-of-pointers field from AssociationStorage
func StageSetFormDivSliceOfPointersToField[T comparable](
	owner any,
	fieldName string,
	sliceField *[]T,
	getCandidates func() []T,
	formDiv *form.FormDiv,
	probe *Probe,
) {
	if formDiv.FormEditAssocButton == nil {
		return
	}
	candidates := getCandidates()
	rowIDs, err := gongprobe.DecodeStringToIntSlice(formDiv.FormEditAssocButton.AssociationStorage)
	if err != nil {
		log.Panic("not a good storage", formDiv.FormEditAssocButton.AssociationStorage)
	}
	res := make([]T, 0, len(rowIDs))
	for _, rowID := range rowIDs {
		idx := int(rowID)
		if idx >= 0 && idx < len(candidates) {
			res = append(res, candidates[idx])
		}
	}
	*sliceField = res
	probe.UpdateSliceOfPointersCallback(owner, fieldName, sliceField)
}

// StageSetAssociationReverseFieldToForm shows reverse references pointing to this instance
func StageSetAssociationReverseFieldToForm(
	ownerStructName string,
	fieldName string,
	referencingNames []string,
	formGroup *form.FormGroup,
	formStage *form.Stage,
) {
	formDiv := (&form.FormDiv{
		Name: ownerStructName + ":" + fieldName,
	}).Stage(formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	val := strings.Join(referencingNames, ", ")
	formField := (&form.FormField{
		Name:       ownerStructName + ":" + fieldName,
		Label:      "(" + ownerStructName + ") -> " + fieldName,
		IsDisabled: true,
		FormFieldString: (&form.FormFieldString{
			Name:  ownerStructName + ":" + fieldName,
			Value: val,
		}).Stage(formStage),
	}).Stage(formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)
}

// StageSetAssociationReverseSliceToForm appends an editable selection button for reverse slice-of-pointers associations
func StageSetAssociationReverseSliceToForm[OwnerT interface {
	GetName() string
	comparable
}, FieldT comparable](
	ownerStructName string,
	fieldName string,
	instance FieldT,
	getOwners func() []OwnerT,
	getSlice func(OwnerT) *[]FieldT,
	formGroup *form.FormGroup,
	probe *Probe,
) {
	divName := ownerStructName + ":" + fieldName
	formDiv := (&form.FormDiv{
		Name: divName,
	}).Stage(probe.formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	owners := getOwners()
	rowIDs := make([]uint, 0)
	for idx, owner := range owners {
		slicePtr := getSlice(owner)
		if slicePtr != nil && slices.Contains(*slicePtr, instance) {
			rowIDs = append(rowIDs, uint(idx))
		}
	}

	storage, err := gongprobe.EncodeIntSliceToString(rowIDs)
	if err != nil {
		log.Panic("Unable to encode reverse association")
	}

	formEditAssocButton := (&form.FormEditAssocButton{
		Name:                divName,
		Label:               "(" + ownerStructName + ") -> " + fieldName,
		AssociationStorage:  storage,
		HasToolTip:          true,
		MatTooltipShowDelay: "1500",
		ToolTipText:         "Edit list of instances of " + ownerStructName + " referencing this element via " + fieldName,
	}).Stage(probe.formStage)
	formDiv.FormEditAssocButton = formEditAssocButton
	formEditAssocButton.OnAssocEditon = &stageSetOnAssocEdition[OwnerT]{
		getCandidates: getOwners,
		typeLabel:     ownerStructName,
		probe:         probe,
	}
}

// StageSetFormDivReverseSliceOfPointersToField updates owner slice-of-pointers fields from a reverse association button
func StageSetFormDivReverseSliceOfPointersToField[OwnerT comparable, FieldT comparable](
	instance FieldT,
	fieldName string,
	getOwners func() []OwnerT,
	getSlice func(OwnerT) *[]FieldT,
	formDiv *form.FormDiv,
	probe *Probe,
) {
	if formDiv.FormEditAssocButton == nil {
		return
	}
	owners := getOwners()
	rowIDs, err := gongprobe.DecodeStringToIntSlice(formDiv.FormEditAssocButton.AssociationStorage)
	if err != nil {
		log.Panic("not a good storage", formDiv.FormEditAssocButton.AssociationStorage)
	}
	selected := make(map[OwnerT]bool, len(rowIDs))
	for _, rowID := range rowIDs {
		idx := int(rowID)
		if idx >= 0 && idx < len(owners) {
			selected[owners[idx]] = true
		}
	}
	for _, owner := range owners {
		slicePtr := getSlice(owner)
		if slicePtr == nil {
			continue
		}
		hasInst := slices.Contains(*slicePtr, instance)
		if selected[owner] && !hasInst {
			*slicePtr = append(*slicePtr, instance)
			probe.UpdateSliceOfPointersCallback(owner, fieldName, slicePtr)
		} else if !selected[owner] && hasInst {
			*slicePtr = slices.DeleteFunc(*slicePtr, func(cand FieldT) bool { return cand == instance })
			probe.UpdateSliceOfPointersCallback(owner, fieldName, slicePtr)
		}
	}
}

// StageSetEnumStringFieldToForm appends a FormFieldSelect dropdown for a string enum
func StageSetEnumStringFieldToForm[TF interface {
	Codes() []string
	CodeValues() []string
	ToString() string
}](
	fieldName string,
	field TF,
	formGroup *form.FormGroup,
	formStage *form.Stage,
) {
	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	formField := (&form.FormField{
		Name:        fieldName,
		Label:       fieldName,
		Placeholder: "",
	}).Stage(formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	formFieldSelect := (&form.FormFieldSelect{
		Name: "enum",
	}).Stage(formStage)
	formField.FormFieldSelect = formFieldSelect

	formFieldSelect.Options = make([]*form.Option, 0)
	for idx, optionCode := range field.Codes() {
		optionValue := field.CodeValues()[idx]

		option := (&form.Option{
			Name: optionCode,
		}).Stage(formStage)

		if field.ToString() == optionValue {
			formFieldSelect.Value = option
		}

		formFieldSelect.Options =
			append(formFieldSelect.Options, option)
	}
}

// StageSetEnumIntFieldToForm appends a FormFieldSelect dropdown for an int enum
func StageSetEnumIntFieldToForm[TF interface {
	Codes() []string
	CodeValues() []int
}](
	fieldName string,
	field TF,
	formGroup *form.FormGroup,
	formStage *form.Stage,
) {
	formDiv := (&form.FormDiv{
		Name: fieldName,
	}).Stage(formStage)
	formGroup.FormDivs = append(formGroup.FormDivs, formDiv)

	formField := (&form.FormField{
		Name:        fieldName,
		Label:       fieldName,
		Placeholder: "",
	}).Stage(formStage)
	formDiv.FormFields = append(formDiv.FormFields, formField)

	formFieldSelect := (&form.FormFieldSelect{
		Name: "enum",
	}).Stage(formStage)
	formField.FormFieldSelect = formFieldSelect

	formFieldSelect.Options = make([]*form.Option, 0)
	for idx, optionCode := range field.Codes() {
		optionValue := field.CodeValues()[idx]

		option := (&form.Option{
			Name: optionCode,
		}).Stage(formStage)

		if any(field) == any(optionValue) {
			formFieldSelect.Value = option
		}

		formFieldSelect.Options =
			append(formFieldSelect.Options, option)
	}
}

// StageSetFormDivEnumStringFieldToField updates a string enum field from the form
func StageSetFormDivEnumStringFieldToField[TF interface {
	FromCodeString(input string) error
}](field TF, formDiv *form.FormDiv) {
	if len(formDiv.FormFields) > 0 && formDiv.FormFields[0].FormFieldSelect != nil && formDiv.FormFields[0].FormFieldSelect.Value != nil {
		_ = field.FromCodeString(formDiv.FormFields[0].FormFieldSelect.Value.GetName())
	}
}

// StageSetFormDivEnumIntFieldToField updates an int enum field from the form
func StageSetFormDivEnumIntFieldToField[TF interface {
	FromCodeString(input string) error
}](field TF, formDiv *form.FormDiv) {
	if len(formDiv.FormFields) > 0 && formDiv.FormFields[0].FormFieldSelect != nil && formDiv.FormFields[0].FormFieldSelect.Value != nil {
		_ = field.FromCodeString(formDiv.FormFields[0].FormFieldSelect.Value.GetName())
	}
}

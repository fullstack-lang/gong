// generated code - do not edit
package models

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/xuri/excelize/v2"
)

func (stage *Stage) SerializeStage(filename string) {
	stage.SerializeStage2(filename, false)
}

func (stage *Stage) SerializeStage2(filename string, addIDs bool) {
	f := stage.__gong__buildExcelizeFile(addIDs)
	if err := f.SaveAs(filename); err != nil {
		fmt.Println("cannot write xl file : ", err)
	}
}

func (stage *Stage) SerializeStageCSV(filename string) {
	stage.SerializeStageCSV2(filename, false)
}

func (stage *Stage) SerializeStageCSV2(filename string, addIDs bool) {
	csvZipBytes, err := stage.SerializeStageCSVAsBytes(addIDs)
	if err != nil {
		fmt.Println("cannot build csv zip : ", err)
		return
	}
	if err := os.WriteFile(filename, csvZipBytes, 0644); err != nil {
		fmt.Println("cannot write csv zip file : ", err)
	}
}

// SerializeStageCSVAsBytes serializes the stage to an in-memory ZIP archive of CSV files and returns the bytes.
func (stage *Stage) SerializeStageCSVAsBytes(addIDs bool) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	{
		// insertion point
		{
			var instances []GongstructIF
			for instance := range stage.AnalysisNeeds {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "AnalysisNeed", instances, (*AnalysisNeed)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Concepts {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Concept", instances, (*Concept)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConceptShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ConceptShape", instances, (*ConceptShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Concerns {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Concern", instances, (*Concern)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernCompositionShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ConcernCompositionShape", instances, (*ConcernCompositionShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernInputShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ConcernInputShape", instances, (*ConcernInputShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernOutputShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ConcernOutputShape", instances, (*ConcernOutputShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ConcernShape", instances, (*ConcernShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ControlPointShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ControlPointShape", instances, (*ControlPointShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Deliverables {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Deliverable", instances, (*Deliverable)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableCompositionShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "DeliverableCompositionShape", instances, (*DeliverableCompositionShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableConceptShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "DeliverableConceptShape", instances, (*DeliverableConceptShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "DeliverableShape", instances, (*DeliverableShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableViewShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "DeliverableViewShape", instances, (*DeliverableViewShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Diagrams {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Diagram", instances, (*Diagram)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Librarys {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Library", instances, (*Library)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.LibraryShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "LibraryShape", instances, (*LibraryShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Notes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Note", instances, (*Note)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteConceptShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "NoteConceptShape", instances, (*NoteConceptShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteDeliverableShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "NoteDeliverableShape", instances, (*NoteDeliverableShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "NoteShape", instances, (*NoteShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteStakeholderShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "NoteStakeholderShape", instances, (*NoteStakeholderShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteTaskShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "NoteTaskShape", instances, (*NoteTaskShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteViewShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "NoteViewShape", instances, (*NoteViewShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Requirements {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Requirement", instances, (*Requirement)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementConceptShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "RequirementConceptShape", instances, (*RequirementConceptShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementConcernShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "RequirementConcernShape", instances, (*RequirementConcernShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "RequirementShape", instances, (*RequirementShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementViewShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "RequirementViewShape", instances, (*RequirementViewShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Stakeholders {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Stakeholder", instances, (*Stakeholder)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.StakeholderCompositionShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "StakeholderCompositionShape", instances, (*StakeholderCompositionShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.StakeholderConcernShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "StakeholderConcernShape", instances, (*StakeholderConcernShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.StakeholderShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "StakeholderShape", instances, (*StakeholderShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.SupportLevels {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "SupportLevel", instances, (*SupportLevel)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Tools {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "Tool", instances, (*Tool)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.Views {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "View", instances, (*View)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ViewConceptShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ViewConceptShape", instances, (*ViewConceptShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
		{
			var instances []GongstructIF
			for instance := range stage.ViewShapes {
				instances = append(instances, instance)
			}
			if err := stage.SerializeCSVZip(zw, "ViewShape", instances, (*ViewShape)(nil).GongGetFieldHeaders(), addIDs); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (stage *Stage) __gong__buildExcelizeFile(addIDs bool) *excelize.File {
	f := excelize.NewFile()
	{
		// insertion point
		{
			var instances []GongstructIF
			for instance := range stage.AnalysisNeeds {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "AnalysisNeed", instances, (*AnalysisNeed)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Concepts {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Concept", instances, (*Concept)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConceptShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ConceptShape", instances, (*ConceptShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Concerns {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Concern", instances, (*Concern)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernCompositionShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ConcernCompositionShape", instances, (*ConcernCompositionShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernInputShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ConcernInputShape", instances, (*ConcernInputShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernOutputShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ConcernOutputShape", instances, (*ConcernOutputShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ConcernShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ConcernShape", instances, (*ConcernShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ControlPointShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ControlPointShape", instances, (*ControlPointShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Deliverables {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Deliverable", instances, (*Deliverable)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableCompositionShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "DeliverableCompositionShape", instances, (*DeliverableCompositionShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableConceptShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "DeliverableConceptShape", instances, (*DeliverableConceptShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "DeliverableShape", instances, (*DeliverableShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.DeliverableViewShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "DeliverableViewShape", instances, (*DeliverableViewShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Diagrams {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Diagram", instances, (*Diagram)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Librarys {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Library", instances, (*Library)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.LibraryShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "LibraryShape", instances, (*LibraryShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Notes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Note", instances, (*Note)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteConceptShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "NoteConceptShape", instances, (*NoteConceptShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteDeliverableShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "NoteDeliverableShape", instances, (*NoteDeliverableShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "NoteShape", instances, (*NoteShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteStakeholderShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "NoteStakeholderShape", instances, (*NoteStakeholderShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteTaskShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "NoteTaskShape", instances, (*NoteTaskShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.NoteViewShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "NoteViewShape", instances, (*NoteViewShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Requirements {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Requirement", instances, (*Requirement)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementConceptShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "RequirementConceptShape", instances, (*RequirementConceptShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementConcernShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "RequirementConcernShape", instances, (*RequirementConcernShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "RequirementShape", instances, (*RequirementShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.RequirementViewShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "RequirementViewShape", instances, (*RequirementViewShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Stakeholders {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Stakeholder", instances, (*Stakeholder)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.StakeholderCompositionShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "StakeholderCompositionShape", instances, (*StakeholderCompositionShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.StakeholderConcernShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "StakeholderConcernShape", instances, (*StakeholderConcernShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.StakeholderShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "StakeholderShape", instances, (*StakeholderShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.SupportLevels {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "SupportLevel", instances, (*SupportLevel)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Tools {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "Tool", instances, (*Tool)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.Views {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "View", instances, (*View)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ViewConceptShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ViewConceptShape", instances, (*ViewConceptShape)(nil).GongGetFieldHeaders(), addIDs)
		}
		{
			var instances []GongstructIF
			for instance := range stage.ViewShapes {
				instances = append(instances, instance)
			}
			stage.SerializeExcelize(f, "ViewShape", instances, (*ViewShape)(nil).GongGetFieldHeaders(), addIDs)
		}
	}

	// Create a style with wrap text enabled
	wrapStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			WrapText: true,
		},
	})
	_ = wrapStyle
	if err != nil {
		fmt.Println("failed to create style:", err)
		return f
	}

	// Create a style with bold text
	boldStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
		},
	})
	_ = boldStyle
	if err != nil {
		fmt.Println("failed to create bold style:", err)
		return f
	}

	// Get all sheet names
	sheetList := f.GetSheetList()

	for _, sheet := range sheetList {
		// Use a lazy iterator instead of loading all rows into memory
		rows, err := f.Rows(sheet)
		if err != nil {
			fmt.Printf("failed to get rows iterator for sheet %q: %v\n", sheet, err)
			continue
		}

		// Check if there is at least one row, and move the iterator to it
		if !rows.Next() {
			rows.Close() // Always close iterators
			continue
		}

		// Read ONLY the first row
		firstRow, err := rows.Columns()

		// Close the iterator immediately since we don't need the rest of the sheet
		rows.Close()

		if err != nil {
			fmt.Printf("failed to get columns for sheet %q: %v\n", sheet, err)
			continue
		}

		// If the first row is completely empty, skip
		if len(firstRow) == 0 {
			continue
		}

		// Track the first and last “used” column in the first row,
		// so we can later apply an AutoFilter from the first to last used col
		var firstUsedColIdx, lastUsedColIdx int

		for colIdx, cellValue := range firstRow {
			if cellValue == "" {
				// Skip columns with empty first-row cells
				continue
			}

			// Convert zero-based colIdx to 1-based for Excelize,
			// then get the column name (A, B, C, etc.)
			colName, err := excelize.ColumnNumberToName(colIdx + 1)
			if err != nil {
				fmt.Printf("failed to convert column number: %v\n", err)
				continue
			}

			// Apply wrap-text style to this entire column
			colRange := colName + ":" + colName
			if err := f.SetColStyle(sheet, colRange, wrapStyle); err != nil {
				fmt.Printf("failed to set col style on %s: %v\n", colRange, err)
				continue
			}

			// Make the first row (cell in row 1) bold in this column
			cellRef := fmt.Sprintf("%s1", colName)
			if err := f.SetCellStyle(sheet, cellRef, cellRef, boldStyle); err != nil {
				fmt.Printf("failed to set cell style on %s: %v\n", cellRef, err)
				continue
			}

			// Update our “first used” and “last used” column indices
			if firstUsedColIdx == 0 {
				firstUsedColIdx = colIdx + 1
			}
			if colIdx+1 > lastUsedColIdx {
				lastUsedColIdx = colIdx + 1
			}
		}

		// If we found at least one non-empty column in row 1, enable AutoFilter
		if firstUsedColIdx != 0 && lastUsedColIdx >= firstUsedColIdx {
			startCol, _ := excelize.ColumnNumberToName(firstUsedColIdx)
			endCol, _ := excelize.ColumnNumberToName(lastUsedColIdx)
			styleRange := fmt.Sprintf("%s:%s", startCol, endCol)
			autoFilterRange := fmt.Sprintf("%s1:%s1", startCol, endCol)
			startCellString := fmt.Sprintf("%s1", startCol)
			endCellString := fmt.Sprintf("%s1", endCol)

			if err := f.SetColStyle(sheet, styleRange, wrapStyle); err != nil {
				fmt.Println("failed to set column style:", err)
				return f
			}

			// Apply the bold style to the first row (A1:XFD1)
			if err := f.SetCellStyle(sheet, startCellString, endCellString, boldStyle); err != nil {
				fmt.Println("failed to set bold style:", err)
				return f
			}

			var opts []excelize.AutoFilterOptions
			if err := f.AutoFilter(sheet, autoFilterRange, opts); err != nil {
				fmt.Printf("failed to enable auto filter on range %s: %v\n", autoFilterRange, err)
			}
		}
	}

	var tab GongExcelizeTabulator
	tab.SetExcelizeFile(f)
	{
		f.DeleteSheet("Sheet1")
	}
	return f
}

// SerializeStageAsBytes serializes the stage to a pure in-memory Excel file and returns the bytes.
func (stage *Stage) SerializeStageAsBytes(addIDs bool) ([]byte, error) {
	f := stage.__gong__buildExcelizeFile(addIDs)
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func __gong__shortenString(s string) string {
	if len(s) > 31 {
		return s[:31]
	}
	return s
}

// GongTabulator is an interface for writing to a table strings
type GongTabulator interface {
	AddSheet(sheetName string)
	AddRow(sheetName string) int
	AddCell(sheetName string, rowId, columnIndex int, value string)
}

type Tabulator = GongTabulator

type GongExcelizeTabulator struct {
	f *excelize.File
}

type ExcelizeTabulator = GongExcelizeTabulator

func (tab *GongExcelizeTabulator) SetExcelizeFile(f *excelize.File) {
	tab.f = f
}

func (tab *GongExcelizeTabulator) AddSheet(sheetName string) {

}

func (tab *GongExcelizeTabulator) AddRow(sheetName string) (rowId int) {
	return
}

func (tab *GongExcelizeTabulator) AddCell(sheetName string, rowId, columnIndex int, value string) {

}

// SerializeExcelize is the Stage method for Excel serialization with optional IDs.
func (stage *Stage) SerializeExcelize(f *excelize.File, name string, instances []GongstructIF, fields []GongFieldHeader, addIDs bool) {
	sheetName := __gong__shortenString(name)

	// Create a new sheet.
	f.NewSheet(sheetName)

	sortedSlice := make([]GongstructIF, len(instances))
	copy(sortedSlice, instances)
	slices.SortFunc(sortedSlice, func(a, b GongstructIF) int {
		return cmp.Compare(a.GetName(), b.GetName())
	})

	line := 1

	for index, fieldHeader := range fields {
		if !addIDs {
			f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(index+1)), line), fieldHeader.Name)
		} else {
			f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+1)), line), fieldHeader.Name)
			switch fieldHeader.GongFieldValueType {
			case GongFieldValueTypePointer:
				f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+2)), line),
					fieldHeader.Name+":"+fieldHeader.TargetGongstructName+":ID")
			case GongFieldValueTypeSliceOfPointers:
				f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+2)), line),
					fieldHeader.Name+":"+fieldHeader.TargetGongstructName+":IDs")
			default:
				// if index is 0, this is the ID of the instance
				if index == 0 {
					f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+2)), line), "ID")
				} else {
					// one have to put the type of the cell
					header := fieldHeader.Name
					switch fieldHeader.GongFieldValueType {
					case GongFieldValueTypeInt:
						header += ":int"
					case GongFieldValueTypeIntDuration:
						header += ":duration"
					case GongFieldValueTypeFloat:
						header += ":float"
					case GongFieldValueTypeBool:
						header += ":bool"
					case GongFieldValueTypeString:
						header += ":string"
					case GongFieldValueTypeDate:
						header += ":date"
					default:
						header += ":basicType"
					}
					header += ":noID"
					f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+2)), line), header)
				}
			}
		}
	}

	// AutoFilter starting from A1
	f.AutoFilter(sheetName,
		fmt.Sprintf("%s%d", GongIntToLetters(int32(1)), line),
		[]excelize.AutoFilterOptions{})

	for _, instance := range sortedSlice {
		line = line + 1

		// 3. Add the ID value in column B

		for index, fieldName := range fields {
			fieldStringValue := stage.GetFieldStringValueFromPointer(instance, fieldName.Name)
			if !addIDs {
				f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(index+1)), line), fieldStringValue.GetValueString())
			} else {
				f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+1)), line), fieldStringValue.GetValueString())
				if index == 0 {
					f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+2)), line), instance.GongGetUUID(stage))
				} else {
					switch fieldStringValue.GongFieldValueType {
					case GongFieldValueTypePointer, GongFieldValueTypeSliceOfPointers:
						f.SetCellStr(sheetName, fmt.Sprintf("%s%d", GongIntToLetters(int32(2*index+2)), line), fieldStringValue.ids)
					}
				}

			}
		}
	}
}

// SerializeExcelizePointer is the Stage method for Excel serialization.
func (stage *Stage) SerializeExcelizePointer[Type GongstructPtr](f *excelize.File) {
	stage.SerializeExcelizePointer2[Type](f, false)
}

// SerializeExcelizePointer2 is the Stage method for Excel serialization with optional IDs.
func (stage *Stage) SerializeExcelizePointer2[Type GongstructPtr](f *excelize.File, addIDs bool) {
	var ret Type
	set := *stage.GetInstancesSet[Type]()
	var instances []GongstructIF
	for key := range set {
		instances = append(instances, key)
	}
	stage.SerializeExcelize(f, ret.GongGetGongstructName(), instances, ret.GongGetFieldHeaders(), addIDs)
}

// SerializeCSVZip writes a CSV entry named "<name>.csv" into zw with optional IDs.
func (stage *Stage) SerializeCSVZip(zw *zip.Writer, name string, instances []GongstructIF, fields []GongFieldHeader, addIDs bool) error {
	w, err := zw.Create(name + ".csv")
	if err != nil {
		return err
	}
	return stage.SerializeCSV(w, instances, fields, addIDs)
}

// SerializeCSV is the Stage method for CSV serialization with optional IDs.
func (stage *Stage) SerializeCSV(w io.Writer, instances []GongstructIF, fields []GongFieldHeader, addIDs bool) error {
	cw := csv.NewWriter(w)

	sortedSlice := make([]GongstructIF, len(instances))
	copy(sortedSlice, instances)
	slices.SortFunc(sortedSlice, func(a, b GongstructIF) int {
		return cmp.Compare(a.GetName(), b.GetName())
	})

	if !addIDs {
		headers := make([]string, len(fields))
		for index, fieldHeader := range fields {
			headers[index] = fieldHeader.Name
		}
		if err := cw.Write(headers); err != nil {
			return err
		}
	} else {
		headers := make([]string, 2*len(fields))
		for index, fieldHeader := range fields {
			headers[2*index] = fieldHeader.Name
			switch fieldHeader.GongFieldValueType {
			case GongFieldValueTypePointer:
				headers[2*index+1] = fieldHeader.Name + ":" + fieldHeader.TargetGongstructName + ":ID"
			case GongFieldValueTypeSliceOfPointers:
				headers[2*index+1] = fieldHeader.Name + ":" + fieldHeader.TargetGongstructName + ":IDs"
			default:
				// if index is 0, this is the ID of the instance
				if index == 0 {
					headers[2*index+1] = "ID"
				} else {
					// one have to put the type of the cell
					header := fieldHeader.Name
					switch fieldHeader.GongFieldValueType {
					case GongFieldValueTypeInt:
						header += ":int"
					case GongFieldValueTypeIntDuration:
						header += ":duration"
					case GongFieldValueTypeFloat:
						header += ":float"
					case GongFieldValueTypeBool:
						header += ":bool"
					case GongFieldValueTypeString:
						header += ":string"
					case GongFieldValueTypeDate:
						header += ":date"
					default:
						header += ":basicType"
					}
					header += ":noID"
					headers[2*index+1] = header
				}
			}
		}
		if err := cw.Write(headers); err != nil {
			return err
		}
	}

	for _, instance := range sortedSlice {
		if !addIDs {
			row := make([]string, len(fields))
			for index, fieldName := range fields {
				fieldStringValue := stage.GetFieldStringValueFromPointer(instance, fieldName.Name)
				row[index] = fieldStringValue.GetValueString()
			}
			if err := cw.Write(row); err != nil {
				return err
			}
		} else {
			row := make([]string, 2*len(fields))
			for index, fieldName := range fields {
				fieldStringValue := stage.GetFieldStringValueFromPointer(instance, fieldName.Name)
				row[2*index] = fieldStringValue.GetValueString()
				if index == 0 {
					row[2*index+1] = instance.GongGetUUID(stage)
				} else {
					switch fieldStringValue.GongFieldValueType {
					case GongFieldValueTypePointer, GongFieldValueTypeSliceOfPointers:
						row[2*index+1] = fieldStringValue.ids
					}
				}
			}
			if err := cw.Write(row); err != nil {
				return err
			}
		}
	}

	cw.Flush()
	return cw.Error()
}

// SerializeCSVPointer is the Stage method for CSV serialization.
func (stage *Stage) SerializeCSVPointer[Type GongstructPtr](w io.Writer) error {
	return stage.SerializeCSVPointer2[Type](w, false)
}

// SerializeCSVPointer2 is the Stage method for CSV serialization with optional IDs.
func (stage *Stage) SerializeCSVPointer2[Type GongstructPtr](w io.Writer, addIDs bool) error {
	var ret Type
	set := *stage.GetInstancesSet[Type]()
	var instances []GongstructIF
	for key := range set {
		instances = append(instances, key)
	}
	return stage.SerializeCSV(w, instances, ret.GongGetFieldHeaders(), addIDs)
}

// SerializeCSVZipPointer is the Stage method for ZIP CSV serialization of a Gongstruct type.
func (stage *Stage) SerializeCSVZipPointer[Type GongstructPtr](zw *zip.Writer) error {
	return stage.SerializeCSVZipPointer2[Type](zw, false)
}

// SerializeCSVZipPointer2 is the Stage method for ZIP CSV serialization of a Gongstruct type with optional IDs.
func (stage *Stage) SerializeCSVZipPointer2[Type GongstructPtr](zw *zip.Writer, addIDs bool) error {
	var ret Type
	set := *stage.GetInstancesSet[Type]()
	var instances []GongstructIF
	for key := range set {
		instances = append(instances, key)
	}
	return stage.SerializeCSVZip(zw, ret.GongGetGongstructName(), instances, ret.GongGetFieldHeaders(), addIDs)
}

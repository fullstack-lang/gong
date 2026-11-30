package models

import "strings"

func formatAllocationHooks(allocs []IF_to_allocation) string {
	if len(allocs) == 0 {
		return ""
	}
	var labels []string
	for _, a := range allocs {
		if a == nil {
			continue
		}
		lbl := strings.TrimSpace(a.GetStructureCounterpartLabel())
		if lbl == "" {
			lbl = strings.TrimSpace(a.GetName())
		}
		if lbl != "" {
			labels = append(labels, lbl)
		}
	}
	if len(labels) == 0 {
		return ""
	}
	return "⇄ " + strings.Join(labels, ", ")
}

func formatDataCorrespondenceHooks(corrs []IF_to_data_correspondence) string {
	if len(corrs) == 0 {
		return ""
	}
	var labels []string
	for _, c := range corrs {
		if c == nil {
			continue
		}
		lbl := strings.TrimSpace(c.GetStructureDataCounterpartLabel())
		if lbl == "" {
			lbl = strings.TrimSpace(c.GetName())
		}
		if lbl != "" {
			labels = append(labels, lbl)
		}
	}
	if len(labels) == 0 {
		return ""
	}
	return "⇄ " + strings.Join(labels, ", ")
}

func withReverseIFTreeBadge(base string, isInRenameMode bool, hook string) string {
	if isInRenameMode || hook == "" {
		return base
	}
	return base + " [" + hook + "]"
}

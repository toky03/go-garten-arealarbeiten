package config

import "strings"

const configurationWorkbookPath = "data/arealarbeit_aufgebot_configuration.xlsx"

func mapHeaders(headerRow []string) map[string]int {
	headers := make(map[string]int, len(headerRow))
	for idx, name := range headerRow {
		headers[strings.ToLower(strings.TrimSpace(name))] = idx
	}
	return headers
}

func valueAt(row []string, headerIndex map[string]int, headerName string, fallbackIdx int) string {
	if idx, ok := headerIndex[strings.ToLower(headerName)]; ok {
		if idx >= 0 && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
		return ""
	}

	if fallbackIdx >= 0 && fallbackIdx < len(row) {
		return strings.TrimSpace(row[fallbackIdx])
	}

	return ""
}

func parseSpreadsheetBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "ja", "x":
		return true
	default:
		return false
	}
}

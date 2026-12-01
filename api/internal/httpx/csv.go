package httpx

import "strings"

// CSVCell stops a spreadsheet from running typed text as a formula: a cell that starts with one of these
// characters gets a leading quote, which spreadsheets show as plain text.
func CSVCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

package pairing_mng_usecase

import (
	"encoding/json"
	"strings"
)

type bulkFilePerson struct {
	Name  string
	Email string
}

type bulkFileGroup struct {
	Mentor  bulkFilePerson
	Mentees []bulkFilePerson
	Sharers []bulkFilePerson
}

type PairingBulkFormatError struct {
	Message string
}

func (e *PairingBulkFormatError) Error() string {
	return e.Message
}

func parseBulkPairFile(data []byte, format string) ([]bulkFileGroup, error) {
	text := stripBOM(string(data))
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		return parseBulkCSV(text)
	case "json":
		return parseBulkJSON(text)
	default:
		return nil, &PairingBulkFormatError{Message: "format は csv または json にしてください"}
	}
}

func parseBulkCSV(text string) ([]bulkFileGroup, error) {
	rows := parseCSVRows(text)
	if len(rows) == 0 || len(rows[0]) == 0 {
		return nil, &PairingBulkFormatError{Message: "ファイルが空です"}
	}
	if strings.ToLower(rows[0][0]) != "mentor" {
		return nil, &PairingBulkFormatError{Message: "先頭列は mentor にしてください"}
	}
	return groupsFromCSVRows(rows)
}

func parseBulkJSON(text string) ([]bulkFileGroup, error) {
	var data []json.RawMessage
	if err := json.Unmarshal([]byte(text), &data); err != nil {
		return nil, &PairingBulkFormatError{Message: "JSONの形式が正しくありません"}
	}
	if len(data) == 0 {
		return nil, &PairingBulkFormatError{Message: "登録するペアがありません"}
	}
	return groupsFromJSON(data)
}

func groupsFromCSVRows(rows [][]string) ([]bulkFileGroup, error) {
	count := 0
	for i := 1; i < len(rows); i++ {
		if !isBlankCSVRow(rows[i]) {
			count++
		}
	}
	if count == 0 {
		return nil, &PairingBulkFormatError{Message: "登録するペアがありません"}
	}
	groups := make([]bulkFileGroup, count)
	w := 0
	for i := 1; i < len(rows); i++ {
		if isBlankCSVRow(rows[i]) {
			continue
		}
		groups[w] = csvRowToBulkGroup(rows[i])
		w++
	}
	return groups, nil
}

func csvRowToBulkGroup(row []string) bulkFileGroup {
	sharerCount := 0
	for i := 2; i < len(row); i++ {
		if row[i] != "" {
			sharerCount++
		}
	}
	sharers := make([]bulkFilePerson, sharerCount)
	w := 0
	for i := 2; i < len(row); i++ {
		if row[i] == "" {
			continue
		}
		sharers[w] = cellToBulkPerson(row[i])
		w++
	}
	mentorCell := ""
	if len(row) > 0 {
		mentorCell = row[0]
	}
	menteeCell := ""
	if len(row) > 1 {
		menteeCell = row[1]
	}
	return bulkFileGroup{Mentor: cellToBulkPerson(mentorCell), Mentees: []bulkFilePerson{cellToBulkPerson(menteeCell)}, Sharers: sharers}
}

func groupsFromJSON(data []json.RawMessage) ([]bulkFileGroup, error) {
	groups := make([]bulkFileGroup, len(data))
	for i := range data {
		group, ok := jsonToBulkGroup(data[i])
		if !ok {
			return nil, &PairingBulkFormatError{Message: "mentor と mentees が必要です"}
		}
		groups[i] = group
	}
	return groups, nil
}

func jsonToBulkGroup(raw json.RawMessage) (bulkFileGroup, bool) {
	var rec struct {
		Mentor  string   `json:"mentor"`
		Mentees []string `json:"mentees"`
		Sharers []string `json:"sharers"`
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		return bulkFileGroup{}, false
	}
	if strings.TrimSpace(rec.Mentor) == "" || rec.Mentees == nil {
		return bulkFileGroup{}, false
	}
	mentees := make([]bulkFilePerson, len(rec.Mentees))
	for i := range rec.Mentees {
		mentees[i] = cellToBulkPerson(rec.Mentees[i])
	}
	sharers, ok := parseBulkSharerStrings(rec.Sharers)
	if !ok {
		return bulkFileGroup{}, false
	}
	return bulkFileGroup{
		Mentor:  cellToBulkPerson(rec.Mentor),
		Mentees: mentees,
		Sharers: sharers,
	}, true
}

func parseBulkSharerStrings(items []string) ([]bulkFilePerson, bool) {
	if len(items) == 0 {
		return nil, true
	}
	out := make([]bulkFilePerson, len(items))
	for i := range items {
		out[i] = cellToBulkPerson(items[i])
	}
	return out, true
}

func cellToBulkPerson(cell string) bulkFilePerson {
	value := strings.TrimSpace(cell)
	if strings.Contains(value, "@") {
		return bulkFilePerson{Email: value}
	}
	return bulkFilePerson{Name: value}
}

func stripBOM(text string) string {
	return strings.TrimPrefix(text, "\uFEFF")
}

func isBlankCSVRow(row []string) bool {
	for i := range row {
		if row[i] != "" {
			return false
		}
	}
	return true
}

func parseCSVRows(text string) [][]string {
	src := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	rows := make([][]string, 0, 8)
	row := make([]string, 0, 4)
	cell := strings.Builder{}
	quoted := false
	for i := 0; i < len(src); i++ {
		ch := src[i]
		if quoted {
			if ch == '"' && i+1 < len(src) && src[i+1] == '"' {
				cell.WriteByte('"')
				i++
				continue
			}
			if ch == '"' {
				quoted = false
				continue
			}
			cell.WriteRune(rune(ch))
			continue
		}
		if ch == '"' {
			quoted = true
			continue
		}
		if ch == ',' {
			row = append(row, strings.TrimSpace(cell.String()))
			cell.Reset()
			continue
		}
		if ch == '\n' {
			row = append(row, strings.TrimSpace(cell.String()))
			rows = append(rows, row)
			row = make([]string, 0, 4)
			cell.Reset()
			continue
		}
		cell.WriteRune(rune(ch))
	}
	if cell.Len() > 0 || len(row) > 0 {
		row = append(row, strings.TrimSpace(cell.String()))
		rows = append(rows, row)
	}
	return rows
}

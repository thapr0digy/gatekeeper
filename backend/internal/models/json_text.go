package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONText is raw JSON stored in a TEXT column. Postgres drivers return TEXT
// values as strings, which json.RawMessage cannot scan, so this type scans
// both string and []byte and writes the JSON back as text.
type JSONText json.RawMessage

// Value implements driver.Valuer, storing empty JSON as NULL.
func (j JSONText) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

// Scan implements sql.Scanner for TEXT, VARCHAR and JSON columns.
func (j *JSONText) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		*j = nil
	case string:
		*j = JSONText(v)
	case []byte:
		*j = append(JSONText(nil), v...)
	default:
		return fmt.Errorf("cannot scan %T into JSONText", value)
	}
	return nil
}

// MarshalJSON emits the stored JSON as-is. Empty values become null, and text
// that is not valid JSON (legacy rows) is emitted as a JSON string so one bad
// row cannot break a whole response.
func (j JSONText) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	if !json.Valid(j) {
		return json.Marshal(string(j))
	}
	return j, nil
}

// UnmarshalJSON stores the incoming JSON value verbatim.
func (j *JSONText) UnmarshalJSON(data []byte) error {
	*j = append(JSONText(nil), data...)
	return nil
}

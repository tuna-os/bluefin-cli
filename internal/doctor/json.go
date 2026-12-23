package doctor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// JSONSchemaVersion identifies the shape WriteJSON emits. Bump it when a field
// is removed, renamed, or changes meaning; adding a field is compatible.
const JSONSchemaVersion = 1

// WriteJSON writes the report to w as one indented, versioned JSON document.
// It returns an error unless the whole document was written.
func WriteJSON(w io.Writer, report Report) error {
	if report.Checks == nil {
		report.Checks = []CheckResult{} // consumers get [], never null
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // notes hold shell commands; keep && readable
	enc.SetIndent("", "  ")
	if err := enc.Encode(struct {
		SchemaVersion int `json:"schema_version"`
		Report
	}{JSONSchemaVersion, report}); err != nil {
		return fmt.Errorf("encoding JSON report: %w", err)
	}

	// Buffer.WriteTo reports short writes; json.Encoder on w would not.
	if _, err := buf.WriteTo(w); err != nil {
		return fmt.Errorf("writing JSON report: %w", err)
	}
	return nil
}

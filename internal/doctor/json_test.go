package doctor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	report := Report{
		Checks: []CheckResult{
			{OK: true, Name: "good"},
			{Warn: true, Name: "iffy", Note: "a && b \x1b[31mred"},
			{Name: "bad", Note: "broken"},
		},
		Failures: 1,
	}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, report); err != nil {
		t.Fatal(err)
	}
	// The exact bytes are the public contract: changing or removing a field
	// must come with a JSONSchemaVersion bump.
	want := `{
  "schema_version": 1,
  "checks": [
    {
      "ok": true,
      "warn": false,
      "name": "good"
    },
    {
      "ok": false,
      "warn": true,
      "name": "iffy",
      "note": "a && b \u001b[31mred"
    },
    {
      "ok": false,
      "warn": false,
      "name": "bad",
      "note": "broken"
    }
  ],
  "failures": 1
}
`
	if buf.String() != want {
		t.Errorf("JSON = %s\nwant %s", buf.String(), want)
	}
}

func TestWriteJSON_NoChecksIsEmptyArray(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, Report{}); err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if string(got["checks"]) != "[]" {
		t.Errorf("checks = %s, want []", got["checks"])
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestWriteJSON_ReportsWriteFailures(t *testing.T) {
	broken := errors.New("disk full")
	for _, tc := range []struct {
		name  string
		write writerFunc
		want  error
	}{
		{"error", func([]byte) (int, error) { return 0, broken }, broken},
		{"short write", func(p []byte) (int, error) { return len(p) - 1, nil }, io.ErrShortWrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := WriteJSON(tc.write, Report{}); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// Package render writes directory.json and README.md from the entries. The
// same entries always give the same bytes.
package render

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/arxdsilva/awesome-ai/internal/entry"
)

// schema is the version of directory.json.
const schema = 1

type directory struct {
	Schema     int              `json:"schema"`
	Audiences  []entry.Audience `json:"audiences"`
	Categories []entry.Category `json:"categories"`
	Entries    []entry.Entry    `json:"entries"`
}

// JSON is directory.json, which arxdsilva.com embeds. It keeps the order of
// entries.
func JSON(entries []entry.Entry) ([]byte, error) {
	if entries == nil {
		entries = []entry.Entry{}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(directory{schema, entry.Audiences(), entry.Categories(), entries}); err != nil {
		return nil, fmt.Errorf("render: directory.json: %w", err)
	}
	return b.Bytes(), nil
}

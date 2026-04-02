package formats

import (
	"encoding/json"
	"go_pet/models" // ← вместо "go_pet/parser"
)

type JSONFormat struct{}

func (f *JSONFormat) Name() string {
	return "json"
}

func (f *JSONFormat) Parse(line string) (*models.LogEntry, error) { // ← parser.LogEntry
	var fields map[string]interface{}
	if err := json.Unmarshal([]byte(line), &fields); err != nil {
		return nil, nil
	}

	entry := &models.LogEntry{ // ← parser.LogEntry
		Raw:    line,
		Fields: fields,
	}

	entry.Timestamp, _ = fields["timestamp"].(string)
	entry.Level, _ = fields["level"].(string)
	entry.Message, _ = fields["message"].(string)

	return entry, nil
}

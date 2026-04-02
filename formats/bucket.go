package formats

import (
	"go_pet/models" // ← вместо "go_pet/parser"/ ← добавить
	"regexp"
)

type BracketFormat struct{}

func (f *BracketFormat) Name() string {
	return "bracket"
}

func (f *BracketFormat) Parse(line string) (*models.LogEntry, error) { // ← parser.LogEntry
	re := regexp.MustCompile(`^\[(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\]\s+(\w+):\s+(.*)$`)
	matches := re.FindStringSubmatch(line)
	if matches == nil {
		return nil, nil
	}

	return &models.LogEntry{ // ← parser.LogEntry
		Timestamp: matches[1],
		Level:     matches[2],
		Message:   matches[3],
		Raw:       line,
	}, nil
}

package formats

import (
	"go_pet/models" // ← вместо "go_pet/parser"
	"regexp"
)

type ApacheFormat struct{}

func (f *ApacheFormat) Name() string {
	return "apache"
}

func (f *ApacheFormat) Parse(line string) (*models.LogEntry, error) {
	re := regexp.MustCompile(`^(\S+)\s+\S+\s+\S+\s+\[([^\]]+)\]\s+"([^"]+)"\s+(\d{3})\s+(\d+|\-)`)
	matches := re.FindStringSubmatch(line)
	if matches == nil {
		return nil, nil
	}

	return &models.LogEntry{
		Timestamp: matches[2],
		Level:     "INFO",
		Message:   matches[3],
		Raw:       line,
		Fields: map[string]interface{}{
			"ip":     matches[1],
			"status": matches[4],
			"size":   matches[5],
		},
	}, nil
}

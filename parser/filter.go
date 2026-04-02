package parser

import (
	"go_pet/models" // ← добавить
	"strings"
	"time"
)

type Filter struct {
	Levels   []string
	FromTime *time.Time
	ToTime   *time.Time
	Keyword  string
	Source   string
}

func (f *Filter) Matches(entry models.LogEntry) bool {

	if len(f.Levels) > 0 {
		found := false
		for _, level := range f.Levels {
			if strings.EqualFold(entry.Level, level) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if f.FromTime != nil || f.ToTime != nil {
		timestamp, err := time.Parse("2006-01-02 15:04:05", entry.Timestamp)
		if err != nil {
			return true
		}

		if f.FromTime != nil && timestamp.Before(*f.FromTime) {
			return false
		}
		if f.ToTime != nil && timestamp.After(*f.ToTime) {
			return false
		}
	}

	if f.Keyword != "" && !strings.Contains(strings.ToLower(entry.Message), strings.ToLower(f.Keyword)) {
		return false
	}

	if f.Source != "" && !strings.Contains(entry.Source, f.Source) {
		return false
	}

	return true
}

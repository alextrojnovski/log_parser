package parser

import (
	"bufio"
	"encoding/json"
	"io"
	"regexp"
)

type Parser struct {
	format string
}

func NewParser(format string) *Parser {
	return &Parser{format: format}
}

func (p *Parser) Parse(r io.Reader) ([]LogEntry, error) {
	var entries []LogEntry
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		entry := p.parseLine(line)
		entries = append(entries, entry)

	}
	return entries, scanner.Err()
}

func (p *Parser) parseLine(line string) LogEntry {
	entry := LogEntry{Raw: line}

	if p.format == "json" {
		if err := json.Unmarshal([]byte(line), &entry.Fields); err == nil {
			entry.Timestamp, _ = entry.Fields["timestamp"].(string)
			entry.Level, _ = entry.Fields["level"].(string)
			entry.Message, _ = entry.Fields["message"].(string)
			return entry
		}
	}

	re := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\s+\[(\w+)\]\s+(.*)$`)
	if matches := re.FindStringSubmatch(line); matches != nil {
		entry.Timestamp = matches[1]
		entry.Level = matches[2]
		entry.Message = matches[3]

	}
	return entry

}

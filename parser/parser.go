package parser

import (
	"bufio"
	"go_pet/formats"
	"go_pet/models" // ← добавить
	"io"
)

type Parser struct {
	formats []models.LogFormat // ← models.LogFormat
}

func NewParser() *Parser {
	return &Parser{
		formats: []models.LogFormat{ // ← models.LogFormat
			&formats.StandardFormat{},
			&formats.BracketFormat{},
			&formats.JSONFormat{},
			&formats.ApacheFormat{},
		},
	}
}

func (p *Parser) AddFormat(format models.LogFormat) { // ← models.LogFormat
	p.formats = append(p.formats, format)
}

func (p *Parser) ParseStream(r io.Reader, handler func(models.LogEntry) error) error { // ← models.LogEntry
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		var entry *models.LogEntry // ← models.LogEntry
		for _, format := range p.formats {
			var err error
			entry, err = format.Parse(line)
			if err != nil {
				return err
			}
			if entry != nil {
				break
			}
		}

		if entry == nil {
			entry = &models.LogEntry{ // ← models.LogEntry
				Raw: line,
			}
		}

		if err := handler(*entry); err != nil {
			return err
		}
	}

	return scanner.Err()
}

func (p *Parser) ParseStreamWithFilter(r io.Reader, filter Filter, handler func(models.LogEntry) error) error {
	return p.ParseStream(r, func(entry models.LogEntry) error {
		if filter.Matches(entry) {
			return handler(entry)
		}
		return nil
	})
}

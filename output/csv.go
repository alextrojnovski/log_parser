package output

import (
	"encoding/csv"
	"go_pet/models"
	"os"
)

type CSVOutput struct {
	file   *os.File
	writer *csv.Writer
}

func NewCSVOutput(filename string) (*CSVOutput, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}

	writer := csv.NewWriter(file)

	// Записываем заголовки
	headers := []string{"Timestamp", "Level", "Message", "Source", "Raw"}
	if err := writer.Write(headers); err != nil {
		return nil, err
	}

	return &CSVOutput{
		file:   file,
		writer: writer,
	}, nil
}

func (c *CSVOutput) Write(entry models.LogEntry) error {
	record := []string{
		entry.Timestamp,
		entry.Level,
		entry.Message,
		entry.Source,
		entry.Raw,
	}

	if err := c.writer.Write(record); err != nil {
		return err
	}

	c.writer.Flush()
	return c.writer.Error()
}

func (c *CSVOutput) Close() error {
	c.writer.Flush()
	return c.file.Close()
}

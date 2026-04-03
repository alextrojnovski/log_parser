package output

import (
	"encoding/json"
	"go_pet/models"
	"os"
)

type JSONOutput struct {
	file    *os.File
	encoder *json.Encoder
}

func NewJSONOutput(filename string) (*JSONOutput, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}

	return &JSONOutput{
		file:    file,
		encoder: json.NewEncoder(file),
	}, nil
}

func (j *JSONOutput) Write(entry models.LogEntry) error {
	return j.encoder.Encode(entry)
}

func (j *JSONOutput) Close() error {
	return j.file.Close()
}

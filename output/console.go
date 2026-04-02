package output

import (
	"fmt"
	"go_pet/models"
)

type ConsoleOutput struct{}

func NewConsoleOutput() *ConsoleOutput {
	return &ConsoleOutput{}
}

func (c *ConsoleOutput) Write(entry models.LogEntry) error {
	fmt.Printf("[%s] %s: %s\n", entry.Timestamp, entry.Level, entry.Message)
	return nil
}

func (c *ConsoleOutput) Close() error {
	return nil
}

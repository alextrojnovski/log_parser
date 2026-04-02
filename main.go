package main

import (
	"fmt"
	"go_pet/models" // ← добавить
	"go_pet/parser"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: log-parser <logfile>")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	p := parser.NewParser()

	filter := parser.Filter{
		Levels: []string{"WARN"},
	}

	fmt.Println("=== Logs with filter (ERROR/WARN + 'database') ===\n")

	err = p.ParseStreamWithFilter(file, filter, func(entry models.LogEntry) error { // ← models.LogEntry
		fmt.Printf("[%s] %s: %s\n", entry.Timestamp, entry.Level, entry.Message)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}

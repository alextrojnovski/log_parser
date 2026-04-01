package main

import (
	"fmt"
	"go_pet/parser"
	"log"
	"os"
)

func main() {
	file, err := os.Open("test.log")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	p := parser.NewParser("auto")

	err = p.ParseStream(file, func(entry parser.LogEntry) error {
		fmt.Printf("[%s] %s: %s\n", entry.Timestamp, entry.Level, entry.Message)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"fmt"
	"go_pet/parser"
	"log"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		log.Fatal("Usage: log parser <logfile")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()
	p := parser.NewParser("json")
	entries, err := p.Parse(file)
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries {
		fmt.Printf("[%s] %s: %s:\n",
			entry.Timestamp,
			entry.Level,
			entry.Message)

	}

}

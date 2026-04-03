package main

import (
	"flag"
	"log"
	"os"

	"go_pet/models"
	"go_pet/output"
	"go_pet/parser"
	"go_pet/storage"
)

func main() {
	// Командные флаги
	filePath := flag.String("file", "", "Path to log file")
	outputFormat := flag.String("format", "console", "Output format: console, json, csv, html")
	outputFile := flag.String("output", "output", "Output file (without extension)")

	// PostgreSQL flags
	pgHost := flag.String("pg-host", "localhost", "PostgreSQL host")
	pgPort := flag.String("pg-port", "5432", "PostgreSQL port")
	pgUser := flag.String("pg-user", "postgres", "PostgreSQL user")
	pgPass := flag.String("pg-pass", "", "PostgreSQL password")
	pgDB := flag.String("pg-db", "logsdb", "PostgreSQL database name")

	flag.Parse()

	if *filePath == "" {
		log.Fatal("Usage: go run main.go -file <logfile> [-pg-host localhost -pg-user postgres -pg-pass password]")
	}

	// Открываем файл
	f, err := os.Open(*filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// Подключаемся к PostgreSQL (если указан пароль)
	var pgStorage *storage.PostgresStorage
	if *pgPass != "" {
		pgStorage, err = storage.NewPostgresStorage(*pgHost, *pgPort, *pgUser, *pgPass, *pgDB)
		if err != nil {
			log.Printf("Warning: Failed to connect to PostgreSQL: %v", err)
		} else {
			defer pgStorage.Close()
			log.Println("Connected to PostgreSQL")
		}
	}

	// Выбираем формат вывода
	var out output.Output
	switch *outputFormat {
	case "json":
		out, err = output.NewJSONOutput(*outputFile + ".json")
	case "csv":
		out, err = output.NewCSVOutput(*outputFile + ".csv")
	case "html":
		out, err = output.NewHTMLOutput(*outputFile + ".html")
	default:
		out = output.NewConsoleOutput()
	}

	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	// Создаем парсер
	p := parser.NewParser()

	count := 0
	err = p.ParseStream(f, func(entry models.LogEntry) error {
		// Выводим в файл/консоль
		if err := out.Write(entry); err != nil {
			return err
		}

		// Сохраняем в PostgreSQL
		if pgStorage != nil {
			logEntry := storage.LogEntry{
				Timestamp: entry.Timestamp,
				Level:     entry.Level,
				Message:   entry.Message,
				Source:    entry.Source,
				Raw:       entry.Raw,
			}
			if err := pgStorage.SaveLog(logEntry); err != nil {
				log.Printf("Warning: failed to save to PostgreSQL: %v", err)
			}
		}

		count++
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	// Сохраняем информацию о файле
	if pgStorage != nil {
		fileInfo, _ := f.Stat()
		pgStorage.SaveFileInfo(*filePath, fileInfo.Size(), count)
	}

	log.Printf("Processed %d lines", count)
}

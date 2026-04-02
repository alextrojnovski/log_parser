package main

import (
	"flag"
	"go_pet/models"
	"go_pet/output"
	"go_pet/parser"
	"log"
	"os"
)

func main() {
	// Параметры командной строки
	filePath := flag.String("file", "", "Path to log file")
	format := flag.String("format", "console", "Output format: console, json, csv, html")
	outputFile := flag.String("output", "output", "Output file name (without extension)")
	parallel := flag.Int("parallel", 1, "Number of parallel workers")
	level := flag.String("level", "", "Filter by level (ERROR,WARN,INFO,DEBUG)")
	keyword := flag.String("keyword", "", "Filter by keyword")
	flag.Parse()

	if *filePath == "" {
		log.Fatal("Usage: go run main.go -file <logfile> [-format console|json|csv|html] [-output name] [-parallel N]")
	}

	// Открываем файл
	file, err := os.Open(*filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Создаем парсер
	p := parser.NewParser()

	// Настраиваем фильтр
	filter := parser.Filter{}
	if *level != "" {
		// Можно передать несколько уровней через запятую
		filter.Levels = []string{*level}
	}
	if *keyword != "" {
		filter.Keyword = *keyword
	}

	// Создаем вывод
	var out output.Output

	switch *format {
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

	// Парсим с параллельной обработкой
	workerPool := parser.NewWorkerPool(*parallel, p)

	log.Printf("Starting parsing with %d workers, output format: %s\n", *parallel, *format)

	err = workerPool.ParseStreamParallel(file, filter, func(entry models.LogEntry) error {
		return out.Write(entry)
	})

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Parsing completed successfully")
}

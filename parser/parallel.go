package parser

import (
	"bufio"
	"go_pet/models"
	"io"
	"sync"
)

type WorkerPool struct {
	numWorkers int
	parser     *Parser
}

func NewWorkerPool(numWorkers int, parser *Parser) *WorkerPool {
	if numWorkers < 1 {
		numWorkers = 1
	}
	return &WorkerPool{
		numWorkers: numWorkers,
		parser:     parser,
	}
}

func (wp *WorkerPool) ParseStreamParallel(r io.Reader, filter Filter, handler func(models.LogEntry) error) error {
	// Создаем каналы
	lines := make(chan string, 1000)
	results := make(chan models.LogEntry, 1000)
	errors := make(chan error, wp.numWorkers)

	var wg sync.WaitGroup

	// Запускаем воркеры
	for i := 0; i < wp.numWorkers; i++ {
		wg.Add(1)
		go wp.worker(lines, results, errors, &wg, filter)
	}

	// Читаем файл и отправляем строки в канал
	go func() {
		scanner := bufio.NewScanner(r)
		buf := make([]byte, 0, 64*1024)
		scanner.Buffer(buf, 1024*1024)

		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)

		if err := scanner.Err(); err != nil {
			errors <- err
		}
	}()

	// Закрываем results после завершения всех воркеров
	go func() {
		wg.Wait()
		close(results)
		close(errors)
	}()

	// Обрабатываем результаты
	for entry := range results {
		if err := handler(entry); err != nil {
			return err
		}
	}

	// Проверяем ошибки
	for err := range errors {
		if err != nil {
			return err
		}
	}

	return nil
}

func (wp *WorkerPool) worker(lines <-chan string, results chan<- models.LogEntry, errors chan<- error, wg *sync.WaitGroup, filter Filter) {
	defer wg.Done()

	for line := range lines {
		// Парсим строку
		var entry *models.LogEntry
		for _, format := range wp.parser.formats {
			var err error
			entry, err = format.Parse(line)
			if err != nil {
				errors <- err
				continue
			}
			if entry != nil {
				break
			}
		}

		if entry == nil {
			entry = &models.LogEntry{
				Raw: line,
			}
		}

		// Применяем фильтр
		if filter.Matches(*entry) {
			results <- *entry
		}
	}
}

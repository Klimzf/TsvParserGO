package processor

import (
	"fmt"
	"log"
	"path/filepath"
	"time"

	"project/config"
	"project/db"
	"project/parser"
	"project/reporter"
	"project/utils"
)

type Processor struct {
	repo    *db.Repository
	cfg     config.Config
	queue   *FileQueue
	running bool
}

func NewProcessor(cfg config.Config, repo *db.Repository) *Processor {
	return &Processor{
		repo:    repo,
		cfg:     cfg,
		queue:   NewFileQueue(),
		running: false,
	}
}

func (p *Processor) Start() {
	p.running = true
	go p.processQueue()
}

func (p *Processor) Stop() {
	p.running = false
}

func (p *Processor) Enqueue(file string) {
	p.queue.Enqueue(file)
}

func (p *Processor) processQueue() {
	for p.running {
		filePath, ok := p.queue.Dequeue()
		if !ok {
			time.Sleep(1 * time.Second)
			continue
		}

		log.Printf("Processing file: %s", filePath)
		if err := p.processFile(filePath); err != nil {
			utils.LogError(fmt.Errorf("Error processing file %s: %w", filePath, err))
			log.Printf("Error processing file %s: %v", filePath, err)
		}
	}
}

func (p *Processor) processFile(filePath string) error {
	fileName := filepath.Base(filePath)

	isProcessed, err := p.repo.IsFileProcessed(fileName)
	if err != nil {
		utils.LogError(fmt.Errorf("failed to check if file is processed: %w", err))
		return fmt.Errorf("failed to check if file is processed: %w", err)
	}
	if isProcessed {
		log.Printf("File %s already processed, skipping", fileName)
		return nil
	}

	result, parseErr := parser.ParseTSV(filePath)

	if parseErr != nil {
		if err, ok := parseErr.(*parser.ParseError); ok {
			return p.handleFatalFileError(filePath, err)
		}
		utils.LogError(fmt.Errorf("unexpected parse error: %w", parseErr))
		return fmt.Errorf("unexpected parse error: %w", parseErr)
	}

	if len(result.Errors) > 0 {
		p.handleLineErrors(filePath, result.Errors)
	}

	if len(result.Messages) == 0 {
		if err := p.repo.SaveProcessedFile(fileName); err != nil {
			utils.LogError(fmt.Errorf("failed to mark file as processed: %w", err))
			log.Printf("Warning: failed to mark file as processed: %v", err)
		}
		log.Printf("File %s processed with errors, no valid messages", fileName)
		return nil
	}

	if err := p.repo.SaveDeviceMessages(result.Messages); err != nil {
		utils.LogError(fmt.Errorf("failed to save messages to database: %w", err))
		return fmt.Errorf("failed to save messages to database: %w", err)
	}

	if err := p.generateReports(result.Messages); err != nil {
		utils.LogError(fmt.Errorf("failed to generate reports: %w", err))
		log.Printf("Warning: failed to generate reports: %v", err)
	}

	if err := p.repo.SaveProcessedFile(fileName); err != nil {
		utils.LogError(fmt.Errorf("failed to mark file as processed: %w", err))
		return fmt.Errorf("failed to mark file as processed: %w", err)
	}

	log.Printf("Successfully processed file: %s (%d messages)", fileName, len(result.Messages))
	return nil
}

func (p *Processor) handleFatalFileError(filePath string, err *parser.ParseError) error {
	fileName := filepath.Base(filePath)

	log.Printf("FATAL ERROR in file: %s", err.Error())
	utils.LogError(fmt.Errorf("FATAL ERROR in file %s: %v", fileName, err))

	if saveErr := p.repo.SaveFileProcessingError(
		fileName,
		string(err.Type),
		err.Error(),
		err.Line,
	); saveErr != nil {
		utils.LogError(fmt.Errorf("failed to save file error to database: %w", saveErr))
		log.Printf("Warning: failed to save file error to database: %v", saveErr)
	}

	if saveErr := p.repo.SaveProcessedFile(fileName); saveErr != nil {
		utils.LogError(fmt.Errorf("failed to mark file as processed: %w", saveErr))
		log.Printf("Warning: failed to mark file as processed: %v", saveErr)
	}

	return nil
}

func (p *Processor) handleLineErrors(filePath string, errors []parser.ParseError) {
	fileName := filepath.Base(filePath)

	log.Printf("Found %d non-fatal errors in file %s", len(errors), fileName)
	utils.LogError(fmt.Errorf("file %s has %d non-fatal errors", fileName, len(errors)))

	for _, err := range errors {
		if saveErr := p.repo.SaveFileProcessingError(
			fileName,
			string(err.Type),
			err.Error(),
			err.Line,
		); saveErr != nil {
			utils.LogError(fmt.Errorf("failed to save line error: %w", saveErr))
			log.Printf("Warning: failed to save line error: %v", saveErr)
		}
	}
}

func (p *Processor) generateReports(messages []db.DeviceMessage) error {
	messagesByGUID := make(map[string][]db.DeviceMessage)
	for _, msg := range messages {
		messagesByGUID[msg.UnitGUID] = append(messagesByGUID[msg.UnitGUID], msg)
	}

	for guid, msgs := range messagesByGUID {
		filePath := filepath.Join(p.cfg.OutputDir, guid+".pdf")
		if err := reporter.GeneratePDF(filePath, msgs); err != nil {
			utils.LogError(fmt.Errorf("failed to generate PDF for %s: %w", guid, err))
			log.Printf("Warning: failed to generate PDF for %s: %v", guid, err)
		}
	}

	return nil
}

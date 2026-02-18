package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"project/config"
	"project/db"
	"project/handlers"
	"project/processor"
	"project/utils"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	if err := utils.InitErrorLogger(cfg.ErrorLogPath); err != nil {
		log.Printf("Failed to initialize error logger: %v", err)
	}
	defer utils.CloseErrorLogger()

	ensureDir(cfg.WatchDir)
	ensureDir(cfg.OutputDir)

	dbConn, err := db.Connect(cfg)
	if err != nil {
		utils.LogError(fmt.Errorf("Error connecting to database: %w", err))
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer dbConn.Close()

	log.Println("Connected to MySQL database")

	repo := db.NewRepository(dbConn)

	if err := repo.CreateTables(); err != nil {
		utils.LogError(fmt.Errorf("Error creating tables: %w", err))
		log.Fatalf("Error creating tables: %v", err)
	}
	log.Println("Database tables created/verified")

	proc := processor.NewProcessor(cfg, repo)
	proc.Start()
	defer proc.Stop()

	go startFileWatcher(cfg, repo, proc)

	apiHandler := handlers.NewAPIHandler(repo)
	http.HandleFunc("/api/device-data", apiHandler.GetDeviceData)

	port := ":" + cfg.ServerPort
	log.Printf("Starting API server on http://localhost%s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		utils.LogError(fmt.Errorf("Error starting server: %w", err))
		log.Fatalf("Error starting server: %v", err)
	}
}

func ensureDir(dir string) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			utils.LogError(fmt.Errorf("Error creating directory %s: %w", dir, err))
			log.Fatalf("Error creating directory %s: %v", dir, err)
		}
		log.Printf("Created directory: %s", dir)
	}
}

func startFileWatcher(cfg config.Config, repo *db.Repository, proc *processor.Processor) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		processedFiles, err := repo.GetProcessedFiles()
		if err != nil {
			utils.LogError(fmt.Errorf("Error getting processed files: %w", err))
			log.Printf("Error getting processed files: %v", err)
			continue
		}

		newFiles, err := utils.GetNewFiles(cfg.WatchDir, processedFiles)
		if err != nil {
			utils.LogError(fmt.Errorf("Error scanning directory: %w", err))
			log.Printf("Error scanning directory: %v", err)
			continue
		}

		for _, file := range newFiles {
			proc.Enqueue(file)
			log.Printf("Added to queue: %s", file)
		}
	}
}

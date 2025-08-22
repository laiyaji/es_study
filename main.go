package main

import (
	"es_study/core"
	"es_study/docs"
	"es_study/global"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Initialize performance monitoring
	perfStats := global.GetPerformanceStats()

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Initialize Elasticsearch connection
	log.Println("Initializing Elasticsearch connection...")
	core.EsConnect()

	// Perform health check
	if err := global.HealthCheck(); err != nil {
		log.Fatalf("Elasticsearch health check failed: %v", err)
	}
	log.Println("Elasticsearch connection established successfully")

	// Start performance monitoring in background
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				perfStats.LogStats()
			case <-sigChan:
				return
			}
		}
	}()

	// Execute operations
	log.Println("Starting document operations...")
	
	// Example operations - in production, these would be called based on application logic
	executeOperations()

	// Wait for shutdown signal or completion
	select {
	case <-sigChan:
		log.Println("Received shutdown signal")
	case <-time.After(1 * time.Second):
		log.Println("Operations completed")
	}

	// Cleanup and final stats
	cleanup(perfStats)
}

func executeOperations() {
	// Uncomment the operations you want to run
	// indexs.CreateIndex()
	
	// docs.DocCreateBatch()
	// docs.DocFind()
	docs.DocUpdate()
	// docs.DocDeleteBatch()
}

func cleanup(perfStats *global.PerformanceStats) {
	log.Println("Cleaning up resources...")
	
	// Log final performance statistics
	perfStats.LogStats()
	
	// Cleanup Elasticsearch client
	global.CleanupESClient()
	
	log.Println("Application shutdown complete")
}

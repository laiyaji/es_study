package docs

import (
	"context"
	"es_study/global"
	"es_study/models"
	"fmt"
	"log"
	"time"

	"github.com/olivere/elastic/v7"
)

const (
	// Optimal batch size for Elasticsearch bulk operations
	DefaultBatchSize = 1000
	// Timeout for bulk operations
	BulkTimeout = 30 * time.Second
)

// DocCreateBatch creates documents in batches with optimized performance
func DocCreateBatch() {
	list := []models.UserModel{
		{
			Title:     "这是我的生活",
			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		},
		{
			Title:     "你好啊，枫枫",
			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		},
		{
			Title:     "这是我的枫枫",
			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		},
	}

	if err := BatchCreateDocuments(list); err != nil {
		log.Printf("Batch create failed: %v", err)
	}
}

// BatchCreateDocuments optimized batch creation with proper error handling and performance tuning
func BatchCreateDocuments(documents []models.UserModel) error {
	if len(documents) == 0 {
		return fmt.Errorf("no documents to create")
	}

	// Process documents in chunks for optimal performance
	for i := 0; i < len(documents); i += DefaultBatchSize {
		end := i + DefaultBatchSize
		if end > len(documents) {
			end = len(documents)
		}

		chunk := documents[i:end]
		if err := processBatch(chunk); err != nil {
			return fmt.Errorf("failed to process batch %d-%d: %w", i, end-1, err)
		}
	}

	return nil
}

// processBatch handles a single batch of documents with optimized settings
func processBatch(documents []models.UserModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), BulkTimeout)
	defer cancel()

	// Create bulk request with optimized settings
	bulk := global.ESClient.Bulk().
		Index(models.UserModel{}.Index()).
		Refresh("wait_for"). // More efficient than "true"
		Timeout("30s")

	// Add documents to bulk request
	for _, model := range documents {
		req := elastic.NewBulkCreateRequest().Doc(model)
		bulk.Add(req)
	}

	// Execute bulk request
	start := time.Now()
	res, err := bulk.Do(ctx)
	duration := time.Since(start)

	if err != nil {
		return fmt.Errorf("bulk request failed: %w", err)
	}

	// Check for partial failures
	if res.Errors {
		var failedItems []string
		for _, item := range res.Items {
			for _, op := range item {
				if op.Error != nil {
					failedItems = append(failedItems, fmt.Sprintf("ID: %s, Error: %s", op.Id, op.Error.Reason))
				}
			}
		}
		if len(failedItems) > 0 {
			log.Printf("Partial bulk operation failures: %v", failedItems)
		}
	}

	// Log performance metrics
	log.Printf("Bulk operation completed: %d documents, %d succeeded, %d failed, duration: %v",
		len(documents), len(res.Succeeded()), len(res.Failed()), duration)

	return nil
}

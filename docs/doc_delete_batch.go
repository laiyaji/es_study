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

// DocDeleteBatch deletes documents in batches with optimized performance
func DocDeleteBatch() {
	idList := []string{
		"tGcofYkBWS69Op6QHJ2g",
		"tWcpfYkBWS69Op6Q050w",
	}

	if err := BatchDeleteDocuments(idList); err != nil {
		log.Printf("Batch delete failed: %v", err)
	}
}

// BatchDeleteDocuments optimized batch deletion with proper error handling
func BatchDeleteDocuments(documentIDs []string) error {
	if len(documentIDs) == 0 {
		return fmt.Errorf("no document IDs provided for deletion")
	}

	// Process documents in chunks for optimal performance
	for i := 0; i < len(documentIDs); i += DefaultBatchSize {
		end := i + DefaultBatchSize
		if end > len(documentIDs) {
			end = len(documentIDs)
		}

		chunk := documentIDs[i:end]
		if err := processDeleteBatch(chunk); err != nil {
			return fmt.Errorf("failed to process delete batch %d-%d: %w", i, end-1, err)
		}
	}

	return nil
}

// processDeleteBatch handles a single batch of document deletions
func processDeleteBatch(documentIDs []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), BulkTimeout)
	defer cancel()

	// Create bulk delete request with optimized settings
	bulk := global.ESClient.Bulk().
		Index(models.UserModel{}.Index()).
		Refresh("wait_for").
		Timeout("30s")

	// Add delete requests to bulk
	for _, id := range documentIDs {
		req := elastic.NewBulkDeleteRequest().Id(id)
		bulk.Add(req)
	}

	// Execute bulk delete request
	start := time.Now()
	res, err := bulk.Do(ctx)
	duration := time.Since(start)

	if err != nil {
		return fmt.Errorf("bulk delete request failed: %w", err)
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
			log.Printf("Partial bulk delete failures: %v", failedItems)
		}
	}

	// Log performance metrics
	log.Printf("Bulk delete completed: %d documents, %d succeeded, %d failed, duration: %v",
		len(documentIDs), len(res.Succeeded()), len(res.Failed()), duration)

	return nil
}

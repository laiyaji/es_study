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
	// Default update timeout
	UpdateTimeout = 10 * time.Second
)

// DocUpdate performs optimized document update with proper error handling
func DocUpdate() {
	updateData := map[string]interface{}{
		"user_name": "你好枫枫",
	}

	if err := UpdateDocument("vmdnfYkBWS69Op6QEp2Y", updateData); err != nil {
		log.Printf("Document update failed: %v", err)
		return
	}

	log.Println("Document updated successfully")
}

// UpdateDocument performs optimized document update with timeout and error handling
func UpdateDocument(documentID string, updateData map[string]interface{}) error {
	if documentID == "" {
		return fmt.Errorf("document ID cannot be empty")
	}
	if len(updateData) == 0 {
		return fmt.Errorf("no update data provided")
	}

	ctx, cancel := context.WithTimeout(context.Background(), UpdateTimeout)
	defer cancel()

	start := time.Now()
	res, err := global.ESClient.Update().
		Index(models.UserModel{}.Index()).
		Id(documentID).
		Doc(updateData).
		Refresh("wait_for").
		Timeout("10s").
		Do(ctx)
	duration := time.Since(start)

	if err != nil {
		return fmt.Errorf("update request failed for document %s: %w", documentID, err)
	}

	// Log performance metrics
	log.Printf("Document update completed: ID=%s, version=%d, duration=%v", 
		res.Id, res.Version, duration)

	return nil
}

// BatchUpdateDocuments performs batch updates with optimized performance
func BatchUpdateDocuments(updates map[string]map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no updates provided")
	}

	ctx, cancel := context.WithTimeout(context.Background(), BulkTimeout)
	defer cancel()

	// Create bulk update request
	bulk := global.ESClient.Bulk().
		Index(models.UserModel{}.Index()).
		Refresh("wait_for").
		Timeout("30s")

	// Add update requests to bulk
	for docID, updateData := range updates {
		req := elastic.NewBulkUpdateRequest().Id(docID).Doc(updateData)
		bulk.Add(req)
	}

	// Execute bulk update
	start := time.Now()
	res, err := bulk.Do(ctx)
	duration := time.Since(start)

	if err != nil {
		return fmt.Errorf("bulk update request failed: %w", err)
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
			log.Printf("Partial bulk update failures: %v", failedItems)
		}
	}

	// Log performance metrics
	log.Printf("Bulk update completed: %d documents, %d succeeded, %d failed, duration: %v",
		len(updates), len(res.Succeeded()), len(res.Failed()), duration)

	return nil
}

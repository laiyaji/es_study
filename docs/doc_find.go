package docs

import (
	"context"
	"encoding/json"
	"es_study/global"
	"es_study/models"
	"fmt"
	"log"
	"time"

	"github.com/olivere/elastic/v7"
)

const (
	// Default search timeout
	SearchTimeout = 10 * time.Second
	// Maximum search results per page
	MaxPageSize = 100
)

// SearchOptions represents search configuration options
type SearchOptions struct {
	Query    elastic.Query
	Page     int
	Limit    int
	SortBy   string
	SortDesc bool
	Fields   []string // Specific fields to return for better performance
}

// DocFind performs optimized document search with proper error handling
func DocFind() {
	options := SearchOptions{
		Query:    elastic.NewTermQuery("title.keyword", "这是我的枫枫"),
		Page:     1,
		Limit:    10,
		SortBy:   "_score",
		SortDesc: true,
		Fields:   []string{"title", "created_at", "user_name"}, // Only fetch needed fields
	}

	results, err := SearchDocuments(options)
	if err != nil {
		log.Printf("Search failed: %v", err)
		return
	}

	fmt.Printf("Found %d documents (total: %d)\n", len(results.Documents), results.Total)
	for _, doc := range results.Documents {
		fmt.Printf("Document: %s\n", string(doc))
	}
}

// SearchResult represents the search response with performance metrics
type SearchResult struct {
	Documents []json.RawMessage
	Total     int64
	Duration  time.Duration
	Page      int
	Limit     int
}

// SearchDocuments performs optimized search with field selection and performance monitoring
func SearchDocuments(options SearchOptions) (*SearchResult, error) {
	// Validate and sanitize input
	if options.Limit <= 0 || options.Limit > MaxPageSize {
		options.Limit = 10
	}
	if options.Page <= 0 {
		options.Page = 1
	}

	from := (options.Page - 1) * options.Limit

	ctx, cancel := context.WithTimeout(context.Background(), SearchTimeout)
	defer cancel()

	// Build search request with optimizations
	searchService := global.ESClient.Search(models.UserModel{}.Index()).
		Query(options.Query).
		From(from).
		Size(options.Limit).
		Timeout("10s")

	// Add field selection for better performance
	if len(options.Fields) > 0 {
		searchService = searchService.FetchSourceContext(elastic.NewFetchSourceContext(true).Include(options.Fields...))
	}

	// Add sorting if specified
	if options.SortBy != "" {
		searchService = searchService.Sort(options.SortBy, options.SortDesc)
	}

	// Execute search with timing
	start := time.Now()
	res, err := searchService.Do(ctx)
	duration := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}

	// Extract documents
	var documents []json.RawMessage
	for _, hit := range res.Hits.Hits {
		documents = append(documents, hit.Source)
	}

	result := &SearchResult{
		Documents: documents,
		Total:     res.Hits.TotalHits.Value,
		Duration:  duration,
		Page:      options.Page,
		Limit:     options.Limit,
	}

	// Log performance metrics
	log.Printf("Search completed: %d results, duration: %v, took: %dms",
		len(documents), duration, res.TookInMillis)

	return result, nil
}

// SearchWithAggregations performs search with aggregations for analytics
func SearchWithAggregations(query elastic.Query, aggs map[string]elastic.Aggregation) (*elastic.SearchResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), SearchTimeout)
	defer cancel()

	searchService := global.ESClient.Search(models.UserModel{}.Index()).
		Query(query).
		Size(0). // Only get aggregations, not documents
		Timeout("10s")

	// Add aggregations
	for name, agg := range aggs {
		searchService = searchService.Aggregation(name, agg)
	}

	start := time.Now()
	res, err := searchService.Do(ctx)
	duration := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("aggregation search failed: %w", err)
	}

	log.Printf("Aggregation search completed: duration: %v, took: %dms",
		duration, res.TookInMillis)

	return res, nil
}

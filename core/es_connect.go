package core

import (
	"context"
	"es_study/global"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/olivere/elastic/v7"
)

// EsConnect establishes optimized connection to Elasticsearch with proper configuration
func EsConnect() {
	// Create HTTP client with optimized settings
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	client, err := elastic.NewClient(
		elastic.SetURL("http://127.0.0.1:9200"),
		elastic.SetSniff(false),
		elastic.SetBasicAuth("elastic", "xxxxxx"),
		elastic.SetHttpClient(httpClient),
		elastic.SetHealthcheckInterval(10*time.Second),
		elastic.SetRetrier(elastic.NewBackoffRetrier(elastic.NewExponentialBackoff(100*time.Millisecond, 30*time.Second))),
		elastic.SetGzip(true), // Enable compression for better network performance
		elastic.SetHealthcheck(true),
		elastic.SetErrorLog(log.New(log.Writer(), "ELASTIC ERROR ", log.LstdFlags)),
	)
	if err != nil {
		log.Fatalf("Failed to create Elasticsearch client: %v", err)
	}

	// Test the connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	info, code, err := client.Ping("http://127.0.0.1:9200").Do(ctx)
	if err != nil {
		log.Fatalf("Failed to ping Elasticsearch: %v", err)
	}
	fmt.Printf("Elasticsearch returned with code %d and version %s\n", code, info.Version.Number)

	global.ESClient = client
}

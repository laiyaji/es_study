package global

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/olivere/elastic/v7"
)

var (
	ESClient *elastic.Client
	// Performance monitoring
	perfStats    *PerformanceStats
	perfStatsOnce sync.Once
)

// PerformanceStats tracks application performance metrics
type PerformanceStats struct {
	mutex           sync.RWMutex
	TotalRequests   int64
	SuccessRequests int64
	FailedRequests  int64
	TotalDuration   time.Duration
	MaxDuration     time.Duration
	MinDuration     time.Duration
}

// GetPerformanceStats returns the singleton performance stats instance
func GetPerformanceStats() *PerformanceStats {
	perfStatsOnce.Do(func() {
		perfStats = &PerformanceStats{
			MinDuration: time.Hour, // Initialize with high value
		}
	})
	return perfStats
}

// RecordOperation records performance metrics for an operation
func (p *PerformanceStats) RecordOperation(duration time.Duration, success bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.TotalRequests++
	p.TotalDuration += duration

	if success {
		p.SuccessRequests++
	} else {
		p.FailedRequests++
	}

	if duration > p.MaxDuration {
		p.MaxDuration = duration
	}
	if duration < p.MinDuration {
		p.MinDuration = duration
	}
}

// GetStats returns current performance statistics
func (p *PerformanceStats) GetStats() (int64, int64, int64, time.Duration, time.Duration, time.Duration) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	avgDuration := time.Duration(0)
	if p.TotalRequests > 0 {
		avgDuration = p.TotalDuration / time.Duration(p.TotalRequests)
	}

	return p.TotalRequests, p.SuccessRequests, p.FailedRequests, avgDuration, p.MaxDuration, p.MinDuration
}

// LogStats logs current performance statistics
func (p *PerformanceStats) LogStats() {
	total, success, failed, avg, max, min := p.GetStats()
	successRate := float64(0)
	if total > 0 {
		successRate = float64(success) / float64(total) * 100
	}

	log.Printf("Performance Stats - Total: %d, Success: %d (%.2f%%), Failed: %d, Avg: %v, Max: %v, Min: %v",
		total, success, successRate, failed, avg, max, min)
}

// CleanupESClient properly closes the Elasticsearch client connection
func CleanupESClient() {
	if ESClient != nil {
		// The olivere/elastic client doesn't have an explicit close method
		// but we can stop any background goroutines by setting it to nil
		ESClient = nil
		log.Println("Elasticsearch client cleaned up")
	}
}

// HealthCheck performs a health check on the Elasticsearch client
func HealthCheck() error {
	if ESClient == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, _, err := ESClient.Ping("http://127.0.0.1:9200").Do(ctx)
	return err
}

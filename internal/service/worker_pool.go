package service

import (
	"context"
	"sync"

	"golang.org/x/sync/semaphore"
)

// BatchResult summarizes the outcome of a batch processing operation.
type BatchResult struct {
	Processed int      `json:"processed"`
	Failed    int      `json:"failed"`
	Skipped   int      `json:"skipped"`
	Errors    []string `json:"errors,omitempty"`
}

// WorkerPool executes tasks concurrently with a bounded number of workers.
type WorkerPool struct {
	sem     *semaphore.Weighted
	mu      sync.Mutex
	wg      sync.WaitGroup
	result  BatchResult
	maxSize int64
}

// NewWorkerPool creates a worker pool with the given maximum concurrency.
func NewWorkerPool(maxWorkers int) *WorkerPool {
	return &WorkerPool{
		sem:     semaphore.NewWeighted(int64(maxWorkers)),
		maxSize: int64(maxWorkers),
	}
}

// Submit adds a task to the pool. It blocks if all workers are busy.
func (wp *WorkerPool) Submit(ctx context.Context, task func() error) {
	wp.wg.Add(1)
	go func() {
		defer wp.wg.Done()

		if err := wp.sem.Acquire(ctx, 1); err != nil {
			wp.mu.Lock()
			wp.result.Skipped++
			wp.mu.Unlock()
			return
		}
		defer wp.sem.Release(1)

		if err := task(); err != nil {
			wp.mu.Lock()
			wp.result.Failed++
			wp.result.Errors = append(wp.result.Errors, err.Error())
			wp.mu.Unlock()
			return
		}

		wp.mu.Lock()
		wp.result.Processed++
		wp.mu.Unlock()
	}()
}

// Wait blocks until all submitted tasks have completed and returns the result.
func (wp *WorkerPool) Wait() BatchResult {
	wp.wg.Wait()
	return wp.result
}

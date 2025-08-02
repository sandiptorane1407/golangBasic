package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func DoAllWork2() error {
	resultChan := make(chan respChan, 1) // Buffered channel to avoid blocking

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var once sync.Once

	var wg sync.WaitGroup
	// Start workers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go calculateWorkDone(ctx, i, resultChan, &once, &wg)
	}

	// Wait for results or context cancellation
	var firstResult respChan
	var receivedResult bool
	var i int
	for r := range resultChan {
		fmt.Println("reading loop no.", i)
		if !receivedResult {
			cancel() // Cancel on first successful result or error
			firstResult = r
			receivedResult = true
			close(resultChan)
			break
		}
		i++
	}

	wg.Wait()

	if firstResult.err != nil {
		return firstResult.err
	}

	fmt.Println("result", firstResult.result)
	return nil
}

func calculateWorkDone(ctx context.Context, i int, resultChan chan<- respChan, once *sync.Once, wg *sync.WaitGroup) {
	defer wg.Done()

	select {
	case <-ctx.Done():
		return
	default:
		result, err := work(i)
		fmt.Println("result for ", i, ":", result)
		time.Sleep(time.Second * 2)
		once.Do(func() {
			select {
			case resultChan <- respChan{result: result, err: err}:
			default:
			}
		})
	}
}

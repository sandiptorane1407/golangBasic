package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
)

type respChan struct {
	result int
	err    error
}

func work(i int) (int, error) {
	if rand.Intn(100) < 10 { // 10% of failure
		return 0, errors.New("random error")
	}
	return 100 + i, nil
}

func main() {
	fmt.Printf("doAllWork: %v\n", DoAllWork())
}

func DoAllWork() error {
	var wg sync.WaitGroup

	var resultChan = make(chan respChan)
	var err error
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Make sure it's called to release resources even if no errors

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go calculateWorDone(ctx, &wg, i, resultChan)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	for r := range resultChan {
		if r.err != nil && !errors.Is(r.err, context.Canceled) {
			fmt.Println("err", r.err)
			err = r.err
			cancel() // cancel other goroutine if error in any goroutine
		} else {
			fmt.Println("result", r.result)
		}
	}

	if errors.Is(ctx.Err(), context.Canceled) {
		return err
	}

	return ctx.Err()
}

func calculateWorDone(ctx context.Context, wg *sync.WaitGroup, i int, resp chan respChan) {
	var err error
	var totalResult int
	defer wg.Done()

	defer func() {
		r := respChan{
			result: totalResult,
			err:    err,
		}

		resp <- r
	}()

	for j := 0; j < 10; j++ {
		// Check if any error occurred in any other gorouties:
		select {
		case <-ctx.Done():
			return // Error somewhere, terminate
		default: // Default is must avoid blocking
		}
		var result int
		result, err = work(j)
		if err != nil {
			fmt.Printf("Worker #%d during %d, error: %v\n", i, j, err)
			// resp <- respChan{
			// 	result: totalResult,
			// 	err:    err,
			// }
			return
		}
		fmt.Printf("Worker #%d finished %d, result: %d.\n", i, j, result)
		totalResult += result
	}

	// resp <- respChan{
	// 	result: totalResult,
	// 	err:    err,
	// }
}

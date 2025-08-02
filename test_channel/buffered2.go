package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type result struct {
	Txn int
	err error
}

func write(ch chan result, i int, wg *sync.WaitGroup) {

	res := result{
		Txn: i,
		err: nil,
	}

	defer wg.Done()
	// defer func() {
	// 	ch <-res
	// }()

	if i > 2 {
		fmt.Println("successfully wrote", i, "to ch")
		res.err = errors.New("value greater than 2")
		ch <- res
		return
	}

	fmt.Println("successfully wrote out side if", i, "to ch")
	res.err = nil
	return
}

func main() {
	start := time.Now()
	Start()
	fmt.Println("execution time:", time.Now().UnixNano()-start.UnixNano())
}

func Start() {
	var wg sync.WaitGroup
	wg.Add(5)
	ch := make(chan result)
	for i := 0; i < 5; i++ {
		go write(ch, i, &wg)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	for v := range ch {
		fmt.Println("read value ", v.Txn, "from ch error:",v.err)
	}
}

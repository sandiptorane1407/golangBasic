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

func write(ch chan result, success chan int, i int, wg *sync.WaitGroup) {

	res := result{
		Txn: i,
		err: nil,
	}

	defer wg.Done()

	if i > 2 {
		fmt.Println("successfully wrote", i, "to ch")
		res.err = errors.New("value greater than 2")
		time.Sleep(time.Second*2)
		success <- i
		return
	}

	fmt.Println("successfully wrote out side if", i, "to ch")
	res.err = errors.New("value is less than 2")
	ch <- res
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
	succChan := make(chan int)
	for i := 0; i < 5; i++ {
		go write(ch,succChan, i, &wg)
	}
	//wg.Wait()

	go func() {
		wg.Wait()
	}()

	// for v := range ch {
	// 	bytes, _ := json.Marshal(v)
	// 	fmt.Println("json;",string(bytes))
	// 	fmt.Println("read value ", v.Txn, "from ch error:",v.err)
	// }

	for i:=0; i<5; i++{
		select {
		case v := <- ch :
			fmt.Println("read value ", v.Txn, "from ch error:",v.err)
		case success := <- succChan	:
            fmt.Println("success",success)
		}
	}
}

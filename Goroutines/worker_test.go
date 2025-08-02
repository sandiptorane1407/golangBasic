package main

import (
	"fmt"
	"testing"
	"time"

	"go.uber.org/goleak"
)

func TestDoAllWork(t *testing.T) {
	defer goleak.VerifyNone(t)

	start := time.Now()
	err := DoAllWork()
	fmt.Println("err:", err)
	fmt.Println("time taken", time.Since(start).Milliseconds())
}

package main

import (
	"fmt"
	"go.uber.org/goleak"
	"testing"
	"time"
)

func TestDoAllWork2(t *testing.T) {
	defer goleak.VerifyNone(t)
	start := time.Now()
	err := DoAllWork2()
	fmt.Println("err:", err)
	fmt.Println("time taken", time.Since(start))
}

package main

import (
	"testing"

	"go.uber.org/goleak"
)

func Test_multiGoroutine(t *testing.T) {
	defer goleak.VerifyNone(t)

	multiGoroutine()

}

package main

import (
	"sync"
	"testing"
)

func TestSafeMap_NoConcurrentPanic(t *testing.T) {
	var wg sync.WaitGroup

	safeMap := NewSafeMap()
	safeMap.data["Test"] = "first value"

	wg.Go(func() {
		for range 100 {
			value := safeMap.Get("Test")
			if value != "first value" {
				t.Error("wrong value")
			}
		}
	})

	wg.Go(func() {
		for range 100 {
			value := safeMap.Set("Test", "first value")
			if value != "first value" {
				t.Error("wrong value")
			}
		}
	})

	wg.Wait()
}

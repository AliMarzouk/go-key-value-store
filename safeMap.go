package main

import "sync"

type SafeMap struct {
	mutex sync.RWMutex
	data  map[string]string
}

func (safeMap *SafeMap) Get(key string) string {
	safeMap.mutex.RLock()
	defer safeMap.mutex.RUnlock()
	return safeMap.data[key]
}

func (safeMap *SafeMap) Set(key string, value string) string {
	safeMap.mutex.Lock()
	defer safeMap.mutex.Unlock()
	safeMap.data[key] = value
	return value
}

func NewSafeMap() *SafeMap {
	return &SafeMap{data: make(map[string]string)}
}

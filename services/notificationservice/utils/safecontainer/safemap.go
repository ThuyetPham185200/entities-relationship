package safecontainer

import (
	"sync"
)

type SafeMap struct {
	mu   sync.RWMutex
	data map[string]interface{} // Or any other key/value type
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		data: make(map[string]interface{}),
	}
}

func (sm *SafeMap) Store(key string, value interface{}) {
	sm.mu.Lock()         // Acquire write lock
	defer sm.mu.Unlock() // Release write lock when done
	sm.data[key] = value
}

func (sm *SafeMap) Load(key string) (interface{}, bool) {
	sm.mu.RLock()         // Acquire read lock
	defer sm.mu.RUnlock() // Release read lock when done
	val, ok := sm.data[key]
	return val, ok
}

func (sm *SafeMap) LoadVsDelete(key string) (interface{}, bool) {
	sm.mu.Lock()         // Acquire write lock (we are modifying the map)
	defer sm.mu.Unlock() // Release lock when done

	val, ok := sm.data[key]
	if ok {
		delete(sm.data, key)
	}
	return val, ok
}
func (sm *SafeMap) Delete(key string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.data, key)
}

// ✅ New: check if key exists
func (sm *SafeMap) Contains(key string) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	_, ok := sm.data[key]
	return ok
}

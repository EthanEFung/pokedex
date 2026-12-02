package pokecache

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	cache := NewCache(1 * time.Second)
	defer cache.Close()
	if b, ok := cache.Get("test"); ok || b != nil {
		t.Errorf("Expected nil, got %v", b)
	}

	cache.Add("test", []byte("value"))
	if b, ok := cache.Get("test"); !ok || string(b) != "value" {
		t.Errorf("Expected 'value', got %v", b)
	}
	cache.Add("test", []byte("new value"))
	if b, ok := cache.Get("test"); !ok || string(b) != "new value" {
		t.Errorf("Expected 'new value', got %v", b)
	}

	cache.Add("another", []byte("another value"))
	if b, ok := cache.Get("another"); !ok || string(b) != "another value" {
		t.Errorf("Expected 'another value', got %v", b)
	}
	if b, ok := cache.Get("test"); !ok || string(b) != "new value" {
		t.Errorf("Expected 'new value' after adding 'another', got %v", b)
	}
}

func TestCacheExpirationEntries(t *testing.T) {
	interval := 10 * time.Millisecond
	cache := NewCache(interval)
	defer cache.Close()

	cache.Add("test", []byte("value"))
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := cache.Get("test"); !ok {
			return
		}
		time.Sleep(1 * time.Millisecond)
	}
	t.Errorf("Expected entry to expire, but it did not")
}

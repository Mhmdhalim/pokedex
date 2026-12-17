package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddAndGet(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("page1", []byte("Hello"))

	value, exists := cache.Get("page1")

	if !exists {
		t.Fatal("Expected cache entry to exist")
	}

	if string(value) != "Hello" {
		t.Errorf("Expected Hello, got %s", value)
	}
}

func TestCacheMiss(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("page1", []byte("Hello"))

	value, exists := cache.Get("page156")

	if exists {
		t.Error("Expected cache entry not to exist")
	}

	if value != nil {
		t.Errorf("Expected nil, got %v", value)
	}
}
func TestOverwrite(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("a", []byte("Hello"))
	cache.Add("a", []byte("world"))

	value, exists := cache.Get("a")

	expected := []byte("world")
	if !exists {
		t.Fatal("Expected cache entry to exist")
	}
	if !bytes.Equal(value, expected) {
		t.Errorf("Expected %s, got %s", expected, value)
	}
}
func TestMultipleEntries(t *testing.T) {
	cache := NewCache(time.Minute)

	cases := []struct {
		key      string
		expected []byte
	}{
		{"a", []byte("Hello")},
		{"b", []byte("World")},
		{"c", []byte("Python")},
	}

	for _, tc := range cases {
		cache.Add(tc.key, tc.expected)
	}

	for _, tc := range cases {
		value, exists := cache.Get(tc.key)

		if !exists {
			t.Errorf("Expected key %q to exist", tc.key)
			continue
		}

		if !bytes.Equal(value, tc.expected) {
			t.Errorf(
				"Key %q: Expected %s, got %s",
				tc.key,
				tc.expected,
				value,
			)
		}
	}
}
func TestIndependentCaches(t *testing.T) {
	cache1 := NewCache(time.Minute)
	cache2 := NewCache(time.Minute)

	cache1.Add("a", []byte("Hello"))

	value, exists := cache1.Get("a")

	if !exists || string(value) != "Hello" {
		t.Error("Expected cache1 to contain Hello")
	}

	value, exists = cache2.Get("a")

	if exists || value != nil {
		t.Error("Expected cache2 to be empty")
	}
}

func TestReap(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("old", []byte("Old data"))
	cache.Add("new", []byte("New data"))

	entry := cache.entries["old"]
	entry.createdAt = time.Now().Add(-2 * time.Minute)
	cache.entries["old"] = entry

	cache.reap()

	_, exists := cache.entries["old"]

	if exists {
		t.Error("Expected old entry to be deleted")
	}

	_, exists = cache.entries["new"]

	if !exists {
		t.Error("Expected new entry to remain")
	}
}

func TestExpiration(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("old", []byte("Hello"))

	entry := cache.entries["old"]
	entry.createdAt = time.Now().Add(-2 * time.Minute)
	cache.entries["old"] = entry

	value, exists := cache.Get("old")

	if exists || value != nil {
		t.Error("Expected expired entry to be unavailable")
	}

	_, exists = cache.entries["old"]

	if exists {
		t.Error("Expected expired entry to be deleted")
	}
}

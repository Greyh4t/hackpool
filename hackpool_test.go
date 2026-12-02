package hackpool

import (
	"reflect"
	"sort"
	"strconv"
	"sync"
	"testing"
)

func TestHackPool(t *testing.T) {
	var mu sync.Mutex
	var received []int
	pool := New(2, func(values ...int) {
		mu.Lock()
		defer mu.Unlock()
		sum := 0
		for _, value := range values {
			sum += value
		}
		received = append(received, sum)
	})

	go func() {
		batch := []int{1, 2, 3}
		pool.Push(batch...)
		pool.Push()
		pool.CloseQueue()
	}()
	pool.Run()

	sort.Ints(received)
	if !reflect.DeepEqual(received, []int{0, 6}) {
		t.Fatalf("received %v, want 0 and 6", received)
	}
}

func TestResHackPool(t *testing.T) {
	pool := NewRes(2, func(values ...int) string {
		sum := 0
		for _, value := range values {
			sum += value
		}
		return strconv.Itoa(sum)
	})

	go func() {
		pool.Push(1, "batch", 2, 3)
		pool.Push(2, "empty")
		pool.CloseQueue()
	}()

	got := make(map[int]Result[string])
	for result := range pool.Run() {
		if _, exists := got[result.ID]; exists {
			t.Fatalf("duplicate result ID %d", result.ID)
		}
		got[result.ID] = result
	}
	want := map[int]Result[string]{
		1: {ID: 1, Tag: "batch", Value: "5"},
		2: {ID: 2, Tag: "empty", Value: "0"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("received %v, want %v", got, want)
	}
}

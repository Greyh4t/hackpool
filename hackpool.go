package hackpool

import "sync"

type HackPool[T any] struct {
	numGo    int
	messages chan []T
	function func(...T)
}

func New[T any](numGoroutine int, function func(...T)) *HackPool[T] {
	return &HackPool[T]{
		numGo:    numGoroutine,
		messages: make(chan []T),
		function: function,
	}
}

func (c *HackPool[T]) Push(data ...T) {
	c.messages <- data
}

func (c *HackPool[T]) CloseQueue() {
	close(c.messages)
}

func (c *HackPool[T]) Run() {
	var wg sync.WaitGroup

	wg.Add(c.numGo)

	for i := 0; i < c.numGo; i++ {
		go func() {
			for v := range c.messages {
				c.function(v...)
			}
			wg.Done()
		}()
	}

	wg.Wait()
}

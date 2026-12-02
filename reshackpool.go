package hackpool

import "sync"

type ResHackPool[T, R any] struct {
	numGo    int
	messages chan arg[T]
	function func(...T) R
}

type Result[R any] struct {
	ID    int
	Tag   string
	Value R
}

type arg[T any] struct {
	ID   int
	Tag  string
	Data []T
}

func NewRes[T, R any](numGoroutine int, function func(...T) R) *ResHackPool[T, R] {
	return &ResHackPool[T, R]{
		numGo:    numGoroutine,
		messages: make(chan arg[T]),
		function: function,
	}
}

func (c *ResHackPool[T, R]) Push(id int, tag string, data ...T) {
	c.messages <- arg[T]{ID: id, Tag: tag, Data: data}
}

func (c *ResHackPool[T, R]) CloseQueue() {
	close(c.messages)
}

func (c *ResHackPool[T, R]) Run() <-chan Result[R] {
	var wg sync.WaitGroup
	rc := make(chan Result[R])

	wg.Add(c.numGo)
	for i := 0; i < c.numGo; i++ {
		go func() {
			for task := range c.messages {
				r := c.function(task.Data...)
				rc <- Result[R]{ID: task.ID, Tag: task.Tag, Value: r}
			}
			wg.Done()
		}()
	}

	go func() {
		wg.Wait()
		close(rc)
	}()
	return rc
}

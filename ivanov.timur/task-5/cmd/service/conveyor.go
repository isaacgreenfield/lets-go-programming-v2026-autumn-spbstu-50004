package service

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound = errors.New("channel not found")
	ErrClosed       = errors.New("conveyor is closed")
	ErrAlreadyRun   = errors.New("conveyor is already running or closed")
)

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error

	running   bool
	closed    bool
	stopCh    chan struct{}
	stopOnce  sync.Once
	closeOnce sync.Once
	sendWg    sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		stopCh:   make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreateChanLocked(name string) chan string {
	if ch, ok := c.channels[name]; ok {
		return ch
	}
	ch := make(chan string, c.size)
	c.channels[name] = ch
	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChanLocked(input)
	outCh := c.getOrCreateChanLocked(output)

	if fn == nil {
		return
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChans := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChans[i] = c.getOrCreateChanLocked(name)
	}
	outCh := c.getOrCreateChanLocked(output)

	if fn == nil {
		return
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inChans, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChanLocked(input)
	outChans := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChans[i] = c.getOrCreateChanLocked(name)
	}

	if fn == nil {
		return
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChans)
	})
}

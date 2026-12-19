package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix     = "decorated: "
	noDecoratorSubstr   = "no decorator"
	noMultiplexerSubstr = "no multiplexer"
)

var errCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		if ctx.Err() != nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(data, noDecoratorSubstr) {
				return errCantBeDecorated
			}
			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}
			if ctx.Err() != nil {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	idx := 0
	for {
		if ctx.Err() != nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}
			if len(outputs) == 0 {
				continue
			}
			if ctx.Err() != nil {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			case outputs[idx] <- data:
				idx = (idx + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var wg sync.WaitGroup

	for _, in := range inputs {
		in := in
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if ctx.Err() != nil {
					return
				}

				select {
				case <-ctx.Done():
					return
				case data, ok := <-in:
					if !ok {
						return
					}
					if strings.Contains(data, noMultiplexerSubstr) {
						continue
					}
					if ctx.Err() != nil {
						return
					}
					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}()
	}

	wg.Wait()
	return nil
}

package service

import (
	"context"
	"errors"
	"strings"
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

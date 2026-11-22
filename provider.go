package id

import (
	"context"
)

type Provider[T Id] interface {
	NewId(context.Context) (T, error)
	Close() error
}

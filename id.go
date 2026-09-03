package id

import (
	"uuid"
)

type Id interface{ ~string | ~int64 | uuid.UUID }

func NewId[T Id](t T) T {
	return t
}

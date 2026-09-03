package id

import (
	"strconv"
	"uuid"
)

type Id interface{ ~string | ~int64 | uuid.UUID }

func NewId[T Id](t T) T {
	return t
}

func AsString[T Id](id T) string {

	switch v := any(id).(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case uuid.UUID:
		return v.String()
	default:
		return ""
	}
}

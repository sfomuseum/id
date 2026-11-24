package id

import (
	"fmt"
	"reflect"
	"strconv"
)

type Id interface{ ~string | ~int64 }

func NewId[T Id](t T) T {
	return t
}

// FromString is the inverse of AsString.
func FromString[T Id](s string) (T, error) {
	var v T

	rv := reflect.ValueOf(&v).Elem()

	switch rv.Kind() {
	case reflect.String:
		rv.SetString(s)
	case reflect.Int64:
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return v, err
		}
		rv.SetInt(i)
	default:
		return v, fmt.Errorf("unsupported ID type %T", v)
	}

	return v, nil
}

func AsString[T Id](id T) string {

	switch v := any(id).(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return ""
	}
}

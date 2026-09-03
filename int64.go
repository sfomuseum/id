package id

import (
	"reflect"
)

func IsInt64[T Id](id T) bool {
	return reflect.TypeOf(id).Kind() == reflect.Int64
}

package id

import (
	"reflect"
)

func IsString[T Id](id T) bool {
	return reflect.TypeOf(id).Kind() == reflect.String
}

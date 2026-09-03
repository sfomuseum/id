package id

type Id interface{ ~string | ~int64  }

func NewId[T Id](t T) T {
	return t
}

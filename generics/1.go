package main

func getLast[T any](s []T) T {
	if len(s) != 0 {
		return s[len(s)-1]
	}
	var zero T
	return zero
}

func main() {}

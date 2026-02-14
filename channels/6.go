package main

func concurrentFib(n int) []int {
	fibchan := make(chan int)
	go fibonacci(n, fibchan)
	final := []int{}
	for val := range fibchan {
		final = append(final, val)
	}
	return final
}

// don't touch below this line

func fibonacci(n int, ch chan int) {
	x, y := 0, 1
	for i := 0; i < n; i++ {
		ch <- x
		x, y = y, x+y
	}
	close(ch)
}

func main() {}

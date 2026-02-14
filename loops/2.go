package main

func maxMessages(thresh int) int {
	total := 0
	for i := 0; ; i++ {
		msg := 100 + i
		if total+msg > thresh {
			return i
		}
		total += msg
	}
}
func main() {}

package main

func bulkSend(numMessages int) float64 {
	total := 0.0
	for i := 0; i < numMessages; i++ {
		fee := float64(i) * 0.01
		total += 1.0 + fee
	}
	return total
}

func main() {

}

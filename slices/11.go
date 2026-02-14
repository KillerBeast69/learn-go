package main

type cost struct {
	day   int
	value float64
}

func getDayCosts(costs []cost, day int) []float64 {
	arr := []float64{}
	for _, c := range costs {
		if c.day == day {
			arr = append(arr, c.value)
		}
	}
	return arr
}

func main() {

}

package main

func createMatrix(rows, cols int) [][]int {
	arr := make([][]int, rows)
	for i := 0; i < rows; i++ {
		arr[i] = make([]int, cols)
		for j := 0; j < cols; j++ {
			arr[i][j] = i * j
		}
	}
	return arr
}
func main() {}

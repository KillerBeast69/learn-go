package main

func indexOfFirstBadWord(msg []string, badWords []string) int {
	for i, letter := range msg {
		for _, element := range badWords {
			if letter == element {
				return i
			}
		}
	}
	return -1
}

func main() {}

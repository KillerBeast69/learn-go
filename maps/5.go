package main

func updateCounts(messagedUsers []string, validUsers map[string]int) {
	for _, value := range messagedUsers {
		if _, ok := validUsers[value]; !ok {
			continue
		}
		validUsers[value] += 1
	}
}

func main() {}

package main

func getNameCounts(names []string) map[rune]map[string]int {
	mapnames := make(map[rune]map[string]int)
	for _, name := range names {
		runes := []rune(name)
		if len(runes) == 0 {
			continue
		}
		firstchar := name[0]
		_, ok := mapnames[rune(firstchar)]
		if !ok {
			mapnames[rune(firstchar)] = make(map[string]int)
		}
		mapnames[rune(firstchar)][name]++
	}
	return mapnames
}

func main() {}

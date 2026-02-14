package main

import (
	"errors"
)

func getUserMap(names []string, phoneNumbers []int) (map[string]user, error) {
	if len(names) != len(phoneNumbers) {
		return nil, errors.New("invalid sizes")
	}
	usermap := make(map[string]user)
	for i := 0; i < len(names); i++ {
		usermap[names[i]] = user{
			name:        names[i],
			phoneNumber: phoneNumbers[i],
		}
	}
	return usermap, nil
}

type user struct {
	name        string
	phoneNumber int
}

func main() {

}

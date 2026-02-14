package main

import (
	"errors"
)

func deleteIfNecessary(users map[string]user, name string) (deleted bool, err error) {
	exist, ok := users[name]
	if !ok {
		return false, errors.New("not found")
	}
	if exist.scheduledForDeletion {
		delete(users, name)
		return true, nil
	}
	return false, nil

}

type user struct {
	name                 string
	number               int
	scheduledForDeletion bool
}

func main() {}

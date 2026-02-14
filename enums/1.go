package main

import (
	"fmt"
)

func (a *analytics) handleEmailBounce(em email) error {
	err1 := em.recipient.updateStatus(em.status)
	if err1 != nil {
		return fmt.Errorf("error updating user status: %w", &err1)
	}
	err2 := a.track(em.status)
	if err2 != nil {
		return fmt.Errorf("error tracking user bounce: %w", &err2)
	}
	return nil
}

func main() {}

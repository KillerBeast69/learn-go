package main

type Membership struct{
	Type string
	messageCharLimit int	
}

type User struct {
	Name string
	membership
}

func newUser(name string, membershipType string) User {
	limit := 100
	if membershipType == "premium"{
		limit = 1000
	}

	return user{
		Name: name,
		membership: Membership{
			type: memmembershipType,
			messageCharLimit: limit
		}
	}
}

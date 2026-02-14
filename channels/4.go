package main

func addEmailsToQueue(emails []string) chan string {
	buff := make(chan string, len(emails))
	for i := 0; i < len(emails); i++ {
		buff <- emails[i]
	}
	return buff
}

func main() {}

package main

type Analytics struct {
	MessagesTotal     int
	MessagesFailed    int
	MessagesSucceeded int
}

type Message struct {
	Recipient string
	Success   bool
}

func analyzeMessage(p *Analytics, m Message) {
	if m.Success {
		p.MessagesSucceeded++
	} else {
		p.MessagesFailed++
	}
	p.MessagesTotal++
}

// don't touch above this line

// ?

func main() {}

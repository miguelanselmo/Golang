package bot

type Bot interface {
	GetGreeting() string
}
type EnglishBot struct{}

func (EnglishBot) GetGreeting() string {
	return "Hello!"
}

type PortugueseBot struct{}

func (PortugueseBot) GetGreeting() string {
	return "Olá!"
}

func MainBot() {
	eb := EnglishBot{}
	pb := PortugueseBot{}

	printGreeting(eb)
	printGreeting(pb)
}
func printGreeting(b Bot) {
	println(b.GetGreeting())
}

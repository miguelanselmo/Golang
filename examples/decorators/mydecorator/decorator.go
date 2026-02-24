package mydecorator

type Coffe interface {
	Cost() float64
	Description() string
}

type SimpleCoffee struct{}

func (s SimpleCoffee) Cost() float64 {
	return 5.0
}
func (s SimpleCoffee) Description() string {
	return "Simple Coffee"
}

type MilkDecorator struct {
	Coffee Coffe
}

func (m MilkDecorator) Cost() float64 {
	return m.Coffee.Cost() + 1.0
}

func (m MilkDecorator) Description() string {
	return m.Coffee.Description() + ", Milk"
}

type SugarDecorator struct {
	Coffee Coffe
}

func (s SugarDecorator) Cost() float64 {
	return s.Coffee.Cost() + 0.5
}

func (s SugarDecorator) Description() string {
	return s.Coffee.Description() + ", Sugar"
}

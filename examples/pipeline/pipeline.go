package main

type Pipeline[T any] struct {
	steps    []Step[T]
	channels []chan T
}

func (p *Pipeline[T]) AddStep(step Step[T]) {
	p.steps = append(p.steps, step)
	p.channels = append(p.channels, make(chan T))
}

func (p *Pipeline[T]) Setup() {
	// Only add the final output channel if not already done
	if len(p.channels) == len(p.steps) {
		p.channels = append(p.channels, make(chan T))
	}

	for i, step := range p.steps {
		go func(step Step[T], in chan T, out chan T) {
			for data := range in {
				result := step.Execute(data)
				out <- result
			}
			//close(out)
		}(step, p.channels[i], p.channels[i+1])
	}
}

func (p *Pipeline[T]) Execute(input T) T {
	p.Setup()

	// Send input to the first channel
	go func() {
		p.channels[0] <- input
		//close(p.channels[0])
	}()

	// Read result from the last channel
	return <-p.channels[len(p.channels)-1]
}

func NewPipeline[T any]() *Pipeline[T] {
	return &Pipeline[T]{}
}

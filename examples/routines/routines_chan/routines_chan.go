package routines_chan

import (
	"context"
	"log"
	"sync"
	"time"
)

var wg sync.WaitGroup

func send(ctx context.Context, messages []string) error {
	waitChan := make(chan struct{}, 2) // limitar goroutines simultâneas
	for _, message := range messages {
		//limitar o numero de goroutines em execução
		waitChan <- struct{}{}
		wg.Add(1)
		go func(message string) {
			defer wg.Done()
			// Simular processamento da mensagem
			time.Sleep(5 * time.Second)
			log.Println("Processing message:", message)
			<-waitChan // Release semaphore
		}(message)
	}
	wg.Wait()
	close(waitChan)
	return nil
}

func SendTest() {

	messages := []string{"msg1", "msg2", "msg3", "msg4", "msg5"}
	send(context.Background(), messages)
}

func worker(ctx context.Context, messages <-chan string) {
	for msg := range messages {
		log.Println("Processing message:", msg)
	}
}

func sendWithWorkerPool(ctx context.Context, messages []string) error {
	messageChan := make(chan string, len(messages))
	numWorkers := 20

	// Iniciar o pool de workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(ctx, messageChan)
		}()
	}
	for _, msg := range messages {
		messageChan <- msg
	}
	close(messageChan)
	wg.Wait()
	return nil
}

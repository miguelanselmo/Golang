package main

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}

func main() {
	log.Println("Starting Producer...")
	producer()
	log.Println("Producer Finished.")
}

func producer() {
	uri := "amqp://guest:guest@localhost:5672"

	conn, err := amqp.Dial(uri)
	failOnError(err, "failed to connect to RabbitMQ")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "failed to open channel")
	defer ch.Close()

	exchangeMode := "topic"

	switch exchangeMode {
	case "direct":
		exchangeName := "DemoExchange"
		routingKey := "demo-routing-key"
		queueName := "DemoQueue"

		err = ch.ExchangeDeclare(exchangeName, amqp.ExchangeDirect, false, false, false, false, nil)
		failOnError(err, "failed to declare exchange")

		_, err = ch.QueueDeclare(queueName, false, false, false, false, nil)
		failOnError(err, "failed to declare queue")

		err = ch.QueueBind(queueName, routingKey, exchangeName, false, nil)
		failOnError(err, "failed to bind queue")

		for i := 0; i < 10; i++ {
			log.Printf("Sending Message %d", i)
			body := []byte("Message #" + time.Now().Format("150405") + " #" + string(rune(i+'0')))
			err = ch.Publish(exchangeName, routingKey, false, false, amqp.Publishing{
				ContentType: "text/plain",
				Body:        body,
			})
			failOnError(err, "failed to publish")
			time.Sleep(500 * time.Millisecond)
		}

	case "fanout":
		exchangeName := "DemoFanoutExchange"
		err = ch.ExchangeDeclare(exchangeName, amqp.ExchangeFanout, false, false, false, false, nil)
		failOnError(err, "failed to declare exchange")

		for i := 0; i < 10; i++ {
			log.Printf("Sending Message %d", i)
			body := []byte("Message #" + time.Now().Format("150405") + " #" + string(rune(i+'0')))
			err = ch.Publish(exchangeName, "", false, false, amqp.Publishing{
				ContentType: "text/plain",
				Body:        body,
			})
			failOnError(err, "failed to publish")
			time.Sleep(1 * time.Second)
		}

	case "topic":
		exchangeName := "DemoTopicExchange"
		// durable exchange so it survives broker restart
		err = ch.ExchangeDeclare(exchangeName, amqp.ExchangeTopic, true, false, false, false, nil)
		failOnError(err, "failed to declare exchange")

		// Handle returned (unroutable) messages when mandatory=true
		returns := make(chan amqp.Return)
		ch.NotifyReturn(returns)
		go func() {
			for ret := range returns {
				log.Printf("Message returned: %s, replyCode=%d replyText=%s", string(ret.Body), ret.ReplyCode, ret.ReplyText)
				// you can implement requeueing, logging or saving to DB here
			}
		}()

		// enable publisher confirms
		if err := ch.Confirm(false); err != nil {
			log.Printf("channel could not be put into confirm mode: %v", err)
		}
		confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))

		for i := 0; i < 10; i++ {
			routingKey := "demo.topic.odd"
			if i%2 == 0 {
				routingKey = "demo.topic.even"
			}
			log.Printf("Sending Message %d with Routing Key: %s", i, routingKey)
			body := []byte("Message #" + time.Now().Format("150405") + " #" + string(rune(i+'0')))
			err = ch.Publish(
				exchangeName,
				routingKey,
				true,  // mandatory: unroutable messages will be returned
				false, // immediate (deprecated) - set false
				amqp.Publishing{
					ContentType:  "text/plain",
					Body:         body,
					DeliveryMode: amqp.Persistent, // make message persistent
					Timestamp:    time.Now(),
				},
			)
			failOnError(err, "failed to publish")

			// Wait for the confirmation (with a small timeout in real code)
			confirmed := <-confirms
			if !confirmed.Ack {
				log.Printf("publish not acknowledged for message %d", i)
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
}

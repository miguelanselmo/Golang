package main

import (
	"bufio"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}

func main() {
	log.Println("Starting Consumer...")
	consumer()
	log.Println("Consumer Finished.")
}

func consumer() {
	uri := "amqp://guest:guest@localhost:5672"

	conn, err := amqp.Dial(uri)
	failOnError(err, "failed to connect to RabbitMQ")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "failed to open a channel")
	defer ch.Close()

	exchangeMode := "topic"
	consumerName := "" // used so we can cancel later
	var deliveries <-chan amqp.Delivery

	switch exchangeMode {
	case "direct":
		exchangeName := "DemoExchange"
		routingKey := "demo-routing-key"
		queueName := "DemoQueue"

		failOnError(ch.ExchangeDeclare(exchangeName, amqp.ExchangeDirect, false, false, false, false, nil),
			"failed to declare exchange")
		_, err = ch.QueueDeclare(queueName, false, false, false, false, nil)
		failOnError(err, "failed to declare queue")
		failOnError(ch.QueueBind(queueName, routingKey, exchangeName, false, nil), "failed to bind queue")

		failOnError(ch.Qos(1, 0, false), "failed to set QoS")
		deliveries, err = ch.Consume(queueName, consumerName, false, false, false, false, nil)
		failOnError(err, "failed to start consumer for direct")

	case "fanout":
		exchangeName := "DemoFanoutExchange"
		failOnError(ch.ExchangeDeclare(exchangeName, amqp.ExchangeFanout, false, false, false, false, nil),
			"failed to declare fanout exchange")

		// server-named, exclusive, auto-delete queue to mimic original behavior
		q, err := ch.QueueDeclare("", false, true, true, false, nil)
		failOnError(err, "failed to declare server-named queue")
		failOnError(ch.QueueBind(q.Name, "", exchangeName, false, nil), "failed to bind queue")

		failOnError(ch.Qos(1, 0, false), "failed to set QoS")
		deliveries, err = ch.Consume(q.Name, consumerName, false, false, false, false, nil)
		failOnError(err, "failed to start consumer for fanout")

	case "topic":
		exchangeName := "DemoTopicExchange"
		//queueName := "DemoTopicQueue"
		// declare durable topic exchange to match sender's durable exchange
		failOnError(ch.ExchangeDeclare(exchangeName, amqp.ExchangeTopic, true, false, false, false, nil),
			"failed to declare topic exchange")

		q, err := ch.QueueDeclare("", true, false, false, false, nil)
		failOnError(err, "failed to declare server-named queue")
		failOnError(ch.QueueBind(q.Name, "demo.topic.even", exchangeName, false, nil), "failed to bind queue to topic")

		failOnError(ch.Qos(1, 0, false), "failed to set QoS")
		deliveries, err = ch.Consume(q.Name, consumerName, false, false, false, false, nil)
		failOnError(err, "failed to start consumer for topic")
	}

	// consumer goroutine
	done := make(chan struct{})
	go func() {
		for d := range deliveries {
			time.Sleep(1 * time.Second)
			log.Printf("Message Received: %s %s", d.RoutingKey, string(d.Body))
			if err := d.Ack(false); err != nil {
				log.Printf("failed to ack message: %v", err)
			}
		}
		close(done)
	}()

	// wait for user to press Enter, then cancel and close
	log.Println("Press Enter to exit")
	bufio.NewReader(os.Stdin).ReadString('\n')

	// cancel consumer (noWait=false)
	if err := ch.Cancel(consumerName, false); err != nil {
		log.Printf("consumer cancel error: %v", err)
	}

	// wait for consumer goroutine to finish processing outstanding deliveries
	<-done
}

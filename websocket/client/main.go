package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/coder/websocket"
	"github.com/spf13/viper"
)

type Config struct {
	address string
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		log.Printf("Error reading config file, using defaults: %v", err)
		return nil, err
	}
	config := &Config{
		address: viper.GetString("server.address"),
	}
	return config, nil
}

func main() {
	ctx := context.Background()
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
		panic(err)
	}
	conn, _, err := websocket.Dial(ctx, fmt.Sprintf("ws://%s/ws", config.address), nil)
	if err != nil {
		log.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "Client closing connection")

	fmt.Println("Connected to the echo server. Type messages to send (Ctrl+C to exit):")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		message := scanner.Text()

		// Send message to the server
		err = conn.Write(ctx, websocket.MessageText, []byte(message))
		if err != nil {
			log.Printf("Write error: %v", err)
			return
		}

		// Read echoed message from the server
		_, data, err := conn.Read(ctx)
		if err != nil {
			log.Printf("Read error: %v", err)
			return
		}

		fmt.Printf("Echoed: %s\n", data)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from input: %v", err)
	}
}

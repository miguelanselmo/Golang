package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/coder/websocket"
	"github.com/spf13/viper"
)

type Config struct {
	address string
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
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

func echoHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Disable origin verification
	})
	if err != nil {
		log.Println("Failed to accept connection:", err)
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	for {
		msgType, data, err := conn.Read(r.Context())
		if websocket.CloseStatus(err) != -1 {
			log.Println("Connection closed:", err)
			return
		}
		if err != nil {
			log.Println("Read error:", err)
			return
		}

		log.Printf("Received: %s\n", data)

		err = conn.Write(r.Context(), msgType, data)
		if err != nil {
			log.Println("Write error:", err)
			return
		}
	}
}

func main() {
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
		panic(err)
	}
	http.HandleFunc("/ws", echoHandler)
	fmt.Printf("Echo server started at ws://%s/ws\n", config.address)
	log.Fatal(http.ListenAndServe(config.address, nil))
}

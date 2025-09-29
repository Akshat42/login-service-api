package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/segmentio/kafka-go"
)

// Env holds application-wide dependencies, like the database connection.
type Env struct {
	DB          *pgx.Conn
	KafkaWriter *kafka.Writer
}

func main() {
	// 1. Connect to the database
	conn, err := pgx.Connect(context.Background(), "postgres://akshat:1234@localhost:5432/login")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	// 2. Initialize Kafka writer
	kafkaWriter := &kafka.Writer{
		Addr:     kafka.TCP("192.168.1.24:9092"),
		Topic:    "test-login",
		Balancer: &kafka.LeastBytes{},
	}
	defer kafkaWriter.Close()

	// 3. Create an instance of the Env struct with all dependencies
	env := &Env{DB: conn, KafkaWriter: kafkaWriter}

	// 4. Set up HTTP routes using the handlers from the Env struct
	http.HandleFunc("/signup", env.handleSignup)
	http.HandleFunc("/login", env.handleLogin)

	// 5. Start the HTTP server in a goroutine
	fmt.Println("Server starting on port 8080...")
	go func() {
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatalf("ListenAndServe failed: %v", err)
		}
	}()

	// 6. Block forever to keep the main goroutine (and the server) running
	select {}
}

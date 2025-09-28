package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
)

// Env holds application-wide dependencies, like the database connection.
type Env struct {
	DB *pgx.Conn
}

func main() {
	// 1. Connect to the database
	conn, err := pgx.Connect(context.Background(), "postgres://akshat:1234@localhost:5432/login")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	// 2. Create an instance of the Env struct with the database connection
	env := &Env{DB: conn}

	// 3. Set up HTTP routes using the handlers from the Env struct
	http.HandleFunc("/signup", env.handleSignup)
	http.HandleFunc("/login", env.handleLogin)

	// 4. Start the HTTP server in a goroutine
	fmt.Println("Server starting on port 8080...")
	go func() {
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatalf("ListenAndServe failed: %v", err)
		}
	}()

	// 5. Block forever to keep the main goroutine (and the server) running
	select {}
}

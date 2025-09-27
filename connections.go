package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token,omitempty"` // Optional: Add a simple token for demo
}

func main() {
	conn, err := pgx.Connect(context.Background(), "postgres://akshat:1234@localhost:5432/login")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	// Set up HTTP routes
	http.HandleFunc("/signup", func(w http.ResponseWriter, r *http.Request) {
		handleSignup(w, r, conn)
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		handleLogin(w, r, conn)
	})

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))

	rows, err := conn.Query(context.Background(), "select username, password from login")
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("HEY BRO")

	for rows.Next() {
		var name string
		var password string
		err := rows.Scan(&name, &password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error scanning row: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Username:", name, "Password:", password)
	}
	defer rows.Close()
}

func handleSignup(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {

	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are allowed for /signup", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		// If there's an error (e.g., invalid JSON), send a bad request error.
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	// fmt.Println(req)
	_, err2 := conn.Exec(context.Background(), "insert into user_info (username, password) values ($1, $2)", req.Username, req.Password)
	if err2 != nil {
		// If there's an error (e.g., invalid JSON), send a bad request error.
		http.Error(w, err2.Error(), http.StatusBadRequest)
		return
	}

	var response LoginResponse

	response = LoginResponse{
		Success: true,
		Message: "Looks good",
		Token:   "lol",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleLogin(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are allowed for /login", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		// If there's an error (e.g., invalid JSON), send a bad request error.
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var username string
	var passowrd string

	err2 := conn.QueryRow(context.Background(), "select username, password from user_info where username = $1 and password = $2", req.Username, req.Password).Scan(&username, &passowrd)
	if err2 != nil {
		// If there's an error (e.g., invalid JSON), send a bad request error.
		http.Error(w, err2.Error(), http.StatusForbidden)
		return
	}

	var response LoginResponse

	response = LoginResponse{
		Success: true,
		Message: "Looks good",
		Token:   "lol",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

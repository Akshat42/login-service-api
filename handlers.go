package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/segmentio/kafka-go"
)

// handleSignup handles the user creation endpoint.
func (env *Env) handleSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
	}

	// Produce a message to Kafka in a new goroutine
	go func() {
		log.Println("I am here", req.Password, req.Username)
		userJSON, err := json.Marshal(req)
		if err != nil {
			log.Printf("Failed to marshal user data for Kafka: %v", err)
			return
		}
		log.Println("I am here 2", userJSON)
		err = env.KafkaWriter.WriteMessages(context.Background(),
			kafka.Message{
				// Use username as the key for partitioning
				Key:   []byte(req.Username),
				Value: userJSON,
			},
		)

		if err != nil {
			log.Printf("Failed to write message to Kafka: %v", err)
		} else {
			log.Printf("Successfully sent signup message to Kafka for user: %s", req.Username)
		}
	}()

	_, err := env.DB.Exec(context.Background(), "insert into user_info (username, password) values ($1, $2)", req.Username, req.Password)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	response := LoginResponse{
		Success: true,
		Message: "Signup successful",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// handleLogin handles the user authentication endpoint.
func (env *Env) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var username, password string
	err := env.DB.QueryRow(context.Background(), "select username, password from user_info where username = $1 and password = $2", req.Username, req.Password).Scan(&username, &password)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusForbidden)
		return
	}

	response := LoginResponse{
		Success: true,
		Message: "Login successful",
		Token:   "dummy-token", // In a real app, you would generate a JWT here
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

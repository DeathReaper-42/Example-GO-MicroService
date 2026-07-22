package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func processPaymentHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(5 * time.Second)

	response := Response{
		Status:  "success",
		Message: "Payment of $250.00 processed to ledger.",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/process-payment", processPaymentHandler)

	log.Println("Starting Payment Service on :8080...")
	
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

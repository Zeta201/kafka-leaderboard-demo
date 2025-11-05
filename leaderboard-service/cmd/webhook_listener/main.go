// webhook_listener.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Printf("Received webhook: %+v\n", payload)
	w.WriteHeader(http.StatusOK)
}

func main() {
	http.HandleFunc("/webhook", webhookHandler)
	fmt.Println("Webhook listener running on :9000")
	log.Fatal(http.ListenAndServe(":9000", nil))
}

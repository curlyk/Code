package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type AccessRequest struct {
	User     string `json:"user"`
	Location string `json:"location"`
}

type AccessResponse struct {
	Allowed bool   `json:"allowed"`
	Message string `json:"message"`
}

func checkAccessHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Allow the UI to talk to the Backend (CORS)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	// 2. Read the request
	var req AccessRequest
	json.NewDecoder(r.Body).Decode(&req)

	// 3. THE LOGIC
	response := AccessResponse{}

	fmt.Println("Checking Security for:", req.User)
	fmt.Println("Location:", req.Location)

	if req.User == "Admin" && req.Location == "Plant" {
		response.Allowed = true
		response.Message = "✅ ACCESS GRANTED: Vault Unlocked!"
	} else {
		response.Allowed = false
		response.Message = "🚨 ACCESS DENIED!"
	}

	// 4. Send the answer back
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/check-access", checkAccessHandler)
	fmt.Println("🚀 Cargill Security Backend running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func logic() {
	// These are the inputs from our app
	userName := "Admin"
	location := "Cargill Plant"

	fmt.Println("Checking Security for:", userName)

	// THE MAGIC LOGIC
	if userName == "Admin" && location == "Cargill Plant" {
		fmt.Println("✅ ACCESS GRANTED: Opening the Vault!")
	} else if userName == "Admin" && location != "Cargill Plant" {
		fmt.Println("❌ ACCESS DENIED: You are not at the Plant!")
	} else {
		fmt.Println("🚨 ACCESS DENIED: Identity Unknown!")
	}
}

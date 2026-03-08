package main

import (
	"encoding/json"
	"net/http"
)

type EncryptRequest struct {
	Text string `json:"text"`
	Shift int `json:"shift"`
}

type EncryptResponse struct {
	Encrypted string `json:"encrypted"`
}

type DecryptRequest struct {
	Encrypted string `json:"encrypted"`
	Shift int `json:"shift"`
}

type DecryptResponse struct {
	Decrypted string `json:"decrypted"`
}

func encryptHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return 
	}
	var req EncryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req);err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	result := caesarEncrypt(req.Text, req.Shift)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(EncryptResponse{Encrypted: result})
}

func decryptHandler(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return 
	}
	var req DecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req);err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	result := caesarDecrypt(req.Encrypted, req.Shift)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(DecryptResponse{Decrypted: result})
}
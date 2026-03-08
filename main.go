package main

import "net/http"

func mod(a, b int) int {
    return ((a % b) + b) % b
}

func caesarShiftRunner(r rune, shift int)rune {
	if r >= 'a' && r <= 'z' {
		return 'a' + rune(mod(int(r - 'a') + shift, 26))
	}

	if r >= 'A' && r <= 'Z' {
		return 'A' + rune(mod(int(r - 'A') + shift, 26))
	}

	return r
}

func caesarEncrypt(text string, shift int) string {
	out := []rune(text)
	for i, r := range out {
		out[i] = caesarShiftRunner(r, shift)
	}
	return string(out)
}

func caesarDecrypt(text string, shift int) string {
	return caesarEncrypt(text, -shift)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		//w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Handle preflight OPTIONS
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
			next.ServeHTTP(w, r)
		})
	}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/encrypt", encryptHandler)
	mux.HandleFunc("/decrypt", decryptHandler)

	http.ListenAndServe(":8080", mux)
}
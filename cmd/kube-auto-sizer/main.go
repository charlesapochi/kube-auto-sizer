package main

import (
	"crypto/tls"
	"io"
	"log"
	"net/http"

	"kube-auto-sizer/pkg/mutation"
)

func handleMutate(w http.ResponseWriter, r *http.Request) {
	var body []byte
	if r.Body != nil {
		if data, err := io.ReadAll(r.Body); err == nil {
			body = data
		}
	}

	if len(body) == 0 {
		log.Println("Error: Empty request body received")
		http.Error(w, "empty body", http.StatusBadRequest)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		log.Printf("Error: Invalid content type '%s', expected application/json", r.Header.Get("Content-Type"))
		http.Error(w, "invalid content type, expected application/json", http.StatusUnsupportedMediaType)
		return
	}

	responseBytes, err := mutation.ProcessAdmissionReview(body)
	if err != nil {
		log.Printf("Error processing admission review: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseBytes)
}

func main() {
	http.HandleFunc("/mutate", handleMutate)

	server := &http.Server{
		Addr: ":8443",
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
		},
	}

	log.Println("Starting kube-auto-sizer admission webhook server on :8443...")
	log.Fatal(server.ListenAndServeTLS("/etc/webhook/certs/tls.crt", "/etc/webhook/certs/tls.key"))
}

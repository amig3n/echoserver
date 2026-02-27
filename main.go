package main

import (
	"encoding/json"
	"log"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

type Response struct {
	PodName string `json:"podName"`
	Method  string `json:"method"`
	URL     string `json:"url"`
}

func main() {
	r := mux.NewRouter()

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	r.PathPrefix("/").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		podName := os.Getenv("HOSTNAME")
		if podName == "" {
			podName = "unknown"
		}

		resp := Response{
			PodName: podName,
			Method:  r.Method,
			URL:     r.URL.String(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		log.Printf("%s %s - Pod: %s", r.Method, r.URL.String(), podName)
	})

	log.Printf("Listening on :%s", serverPort)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s",serverPort), r))

}

package main

import (
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Logging middleware working 🚀"))
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", homeHandler)

	loggedMux := Logger(mux)

	http.ListenAndServe(":3001", loggedMux)
}